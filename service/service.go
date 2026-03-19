package service

import (
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/patrickmn/go-cache"
	amqp "github.com/rabbitmq/amqp091-go"

	"gitlab.w-hs.de/softwaretechnik/esg-reporting/lexservice/api"
	"gitlab.w-hs.de/softwaretechnik/esg-reporting/lexservice/config"
	"gitlab.w-hs.de/softwaretechnik/esg-reporting/lexservice/types"
)

const defaultReconnectDelay = 5 * time.Second

type LexService struct {
	config         *config.Config
	cache          *cache.Cache
	api            *api.APIManager
	reconnectDelay time.Duration

	mu       sync.RWMutex
	rabbitmq *amqp.Connection
	channel  *amqp.Channel

	closeOnce sync.Once
	stopCh    chan struct{}
}

func NewLexService(cfg *config.Config) (*LexService, error) {
	svc := &LexService{
		config:         cfg,
		cache:          cache.New(cfg.Cache.DefaultExpiration, cfg.Cache.CleanupInterval),
		api:            api.NewAPIManager(cfg.APIs),
		reconnectDelay: cfg.RabbitMQ.ReconnectDelay,
		stopCh:         make(chan struct{}),
	}

	if svc.reconnectDelay <= 0 {
		svc.reconnectDelay = defaultReconnectDelay
	}

	for {
		if err := svc.connect(); err != nil {
			log.Printf("Initial RabbitMQ connection failed: %v. Retrying in %v...", err, svc.reconnectDelay)
			time.Sleep(svc.reconnectDelay)
			continue
		}
		break
	}

	return svc, nil
}

func (s *LexService) connect() error {
	conn, err := amqp.Dial(s.config.RabbitMQ.URL)
	if err != nil {
		return fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("failed to open channel: %w", err)
	}

	_, err = ch.QueueDeclare(
		s.config.RabbitMQ.Queue,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return fmt.Errorf("failed to declare queue: %w", err)
	}

	s.mu.Lock()
	s.rabbitmq = conn
	s.channel = ch
	s.mu.Unlock()

	log.Printf("Connected to RabbitMQ queue %q", s.config.RabbitMQ.Queue)
	return nil
}

func (s *LexService) Start() error {
	log.Printf("[*] LexService is running. Waiting for messages...")

	for {
		select {
		case <-s.stopCh:
			return nil
		default:
		}

		if !s.hasConnection() {
			if err := s.connect(); err != nil {
				log.Printf("RabbitMQ connection failed: %v. Retrying in %v...", err, s.reconnectDelay)
				if !s.waitReconnectDelay() {
					return nil
				}
				continue
			}
		}

		if err := s.consume(); err != nil {
			log.Printf("Consumer interrupted: %v. Reconnecting in %v...", err, s.reconnectDelay)
			s.disconnect()
			if !s.waitReconnectDelay() {
				return nil
			}
			continue
		}

		return nil
	}
}

func (s *LexService) hasConnection() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.rabbitmq != nil && s.channel != nil
}

func (s *LexService) waitReconnectDelay() bool {
	timer := time.NewTimer(s.reconnectDelay)
	defer timer.Stop()

	select {
	case <-s.stopCh:
		return false
	case <-timer.C:
		return true
	}
}

func (s *LexService) consume() error {
	s.mu.RLock()
	ch := s.channel
	conn := s.rabbitmq
	s.mu.RUnlock()

	if ch == nil || conn == nil {
		return fmt.Errorf("rabbitmq channel not available")
	}

	notifyConnClose := conn.NotifyClose(make(chan *amqp.Error, 1))
	notifyChanClose := ch.NotifyClose(make(chan *amqp.Error, 1))

	msgs, err := ch.Consume(
		s.config.RabbitMQ.Queue,
		"",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to register a consumer: %w", err)
	}

	for {
		select {
		case <-s.stopCh:
			return nil
		case err := <-notifyConnClose:
			if err == nil {
				return fmt.Errorf("rabbitmq connection closed")
			}
			return fmt.Errorf("rabbitmq connection closed: %w", err)
		case err := <-notifyChanClose:
			if err == nil {
				return fmt.Errorf("rabbitmq channel closed")
			}
			return fmt.Errorf("rabbitmq channel closed: %w", err)
		case d, ok := <-msgs:
			if !ok {
				return fmt.Errorf("rabbitmq delivery channel closed")
			}
			s.handleMessage(d)
		}
	}
}

func (s *LexService) handleMessage(d amqp.Delivery) {
	log.Printf("Incoming message: %s", d.Body)

	var req types.LexRequest
	response := types.LexResponse{
		CorrelationID: d.CorrelationId,
	}

	// If no reply queue specified, log error and return
	if d.ReplyTo == "" {
		log.Printf("No reply queue specified for message: %s", d.CorrelationId)
		return
	}

	if err := json.Unmarshal(d.Body, &req); err != nil {
		response.Error = fmt.Sprintf("Invalid request format: %v", err)
		s.publishResponse(response, d.ReplyTo)
		return
	}

	response.APIName = req.APIName
	response.Type = req.Type

	service, err := s.api.GetService(req.APIName)
	if err != nil {
		response.Error = err.Error()
		s.publishResponse(response, d.ReplyTo)
		return
	}

	cacheKey := fmt.Sprintf("%s:%s:%s", req.APIName, string(req.Type), req.Payload.Word+req.Payload.SearchQuery)

	if cachedValue, found := s.cache.Get(cacheKey); found {
		response.Payload = cachedValue.(types.ResponsePayload)
		log.Println("Returning cached response")
		s.publishResponse(response, d.ReplyTo)
		return
	}

	var payload types.ResponsePayload
	switch req.Type {
	case types.GetAllWords:
		words, source, err := service.GetAllWords()
		if err != nil {
			response.Error = err.Error()
		} else {
			payload.Source = source
			payload.Words = words
		}

	case types.SearchWords:
		results, source, err := service.SearchWords(req.Payload.SearchQuery)
		if err != nil {
			response.Error = err.Error()
		} else {
			payload.Source = source
			payload.SearchResults = results
		}

	case types.GetDefinition:
		definition, source, err := service.GetDefinition(req.Payload.Word)
		if err != nil {
			response.Error = err.Error()
		} else {
			payload.Source = source
			payload.Word = req.Payload.Word
			payload.Definition = definition
		}

	default:
		response.Error = "unsupported request type"
	}

	if response.Error == "" {
		response.Payload = payload
		s.cache.Set(cacheKey, payload, cache.DefaultExpiration)
	}

	s.publishResponse(response, d.ReplyTo)
}

func (s *LexService) publishResponse(response types.LexResponse, replyTo string) {
	responseBytes, err := json.Marshal(response)
	if err != nil {
		log.Printf("Error marshaling response: %v", err)
		return
	}

	log.Printf("Sending response: %s", responseBytes)

	s.mu.RLock()
	ch := s.channel
	s.mu.RUnlock()

	if ch == nil {
		log.Printf("Error publishing response: RabbitMQ channel unavailable")
		return
	}

	err = ch.Publish(
		"",      // exchange
		replyTo, // routing key - use the reply queue
		false,   // mandatory
		false,   // immediate
		amqp.Publishing{
			ContentType:   "application/json",
			CorrelationId: response.CorrelationID,
			Body:          responseBytes,
		})
	if err != nil {
		log.Printf("Error publishing response: %v", err)
	}
}

func (s *LexService) disconnect() {
	s.mu.Lock()
	ch := s.channel
	conn := s.rabbitmq
	s.channel = nil
	s.rabbitmq = nil
	s.mu.Unlock()

	if ch != nil {
		_ = ch.Close()
	}
	if conn != nil {
		_ = conn.Close()
	}
}

func (s *LexService) Close() {
	s.closeOnce.Do(func() {
		close(s.stopCh)
		s.disconnect()
	})
}
