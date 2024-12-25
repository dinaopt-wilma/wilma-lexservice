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

TODO

## How to use

The service offers three main functions:

- Fetch all words
- Search for word
- Fetch definition for word

...and is meant to be used in conjunction with a RabbitMQ instance.

It offers several data sources. The desired source needs to be specified in the request.

Steps to request the execution of one of those functions:

TODO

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
