# LexService

```
 _               ____                  _          
| |    _____  __/ ___|  ___ _ ____   _(_) ___ ___ 
| |   / _ \ \/ /\___ \ / _ \ '__\ \ / / |/ __/ _ \
| |__|  __/>  <  ___) |  __/ |   \ V /| | (_|  __/
|_____\___/_/\_\|____/ \___|_|    \_/ |_|\___\___|
```

A Lexicon Service created for Wilma

## Setup

This project requires Go version 1.23.1.

Run
```bash
go mod tidy
```
to install the required dependencies

## How to use

The service offers three main functions:

- Fetch all words
- Search for word
- Fetch definition for word

...and is meant to be used in conjunction with a RabbitMQ instance. It will consume and process requests sent to its queue.
For Queue configuration, look at the [.env.example](.env.example).

It offers several data sources. The desired source needs to be specified in the request.

For now, the following data sources are available:
- udb (umweltdatenbank.de)
- wiktionary (de.wiktionary.org)
- custom (read from [the Excel sheet](files/definitions.xlsx))

For the Request and Response structure, see [types/message.go](types/messages.go).

If you wish to implement further data sources, implement the interface defined in [api_interface.go](api/api_interface.go)
into the [api_manager.go](api/api_manager.go) and update this readme.

## Docker
The Dockerfile defines some default env-variables. If you wish to change them,
take a look at the .env.example to see what's available and specify what you want to override
with appropriate -e flags.

Build the image with:
```bash
docker build -t lexservice:latest -f docker/Dockerfile .
```

and run:
```bash
docker run -d lexservice
```

Alternatively, add some of your own env-config, for example:
```bash
docker run -d lexservice -e RABBITMQ_URL="my_url"
```
