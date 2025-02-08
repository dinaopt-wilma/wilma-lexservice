package service

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/patrickmn/go-cache"
	amqp "github.com/rabbitmq/amqp091-go"

	"gitlab.w-hs.de/softwaretechnik/esg-reporting/lexservice/api"
	"gitlab.w-hs.de/softwaretechnik/esg-reporting/lexservice/config"
	"gitlab.w-hs.de/softwaretechnik/esg-reporting/lexservice/types"
)

type LexService struct {
	config   *config.Config
	cache    *cache.Cache
	api      *api.APIManager
	rabbitmq *amqp.Connection
	channel  *amqp.Channel
}

func NewLexService(cfg *config.Config) (*LexService, error) {
	conn, err := amqp.Dial(cfg.RabbitMQ.URL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RabbitMQ: %v", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("failed to open channel: %v", err)
	}

	_, err = ch.QueueDeclare(
		cfg.RabbitMQ.Queue,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to declare queue: %v", err)
	}

	return &LexService{
		config:   cfg,
		cache:    cache.New(cfg.Cache.DefaultExpiration, cfg.Cache.CleanupInterval),
		api:      api.NewAPIManager(cfg.APIs),
		rabbitmq: conn,
		channel:  ch,
	}, nil
}

func (s *LexService) Start() error {
	msgs, err := s.channel.Consume(
		s.config.RabbitMQ.Queue,
		"",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to register a consumer: %v", err)
	}

	forever := make(chan bool)
	go func() {
		for d := range msgs {
			s.handleMessage(d)
		}
	}()

	log.Printf("[*] LexService is running. Press CTRL+C to exit.")
	<-forever

	return nil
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

	err = s.channel.Publish(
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

func (s *LexService) Close() {
	if s.channel != nil {
		s.channel.Close()
	}
	if s.rabbitmq != nil {
		s.rabbitmq.Close()
	}
}
