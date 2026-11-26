# Wilma LexService

```
__        ___ _
\ \      / (_) |_ __ ___   __ _
 \ \ /\ / /| | | '_ ` _ \ / _` |
  \ V  V / | | | | | | | | (_| |
   \_/\_/  |_|_|_| |_| |_|\__,_|
 _               ____                  _
| |    _____  __/ ___|  ___ _ ____   _(_) ___ ___
| |   / _ \ \/ /\___ \ / _ \ '__\ \ / / |/ __/ _ \
| |__|  __/>  <  ___) |  __/ |   \ V /| | (_|  __/
|_____\___/_/\_\|____/ \___|_|    \_/ |_|\___\___|
```

This is the Wilma LexService, ready to explain!

> **Maintenance status:** This repository is no longer actively maintained. Last updated in November 2026.

Funded by the European Union and the State of North Rhine-Westphalia
(EFRE/JTF NRW 2021–2027). See [Funding notice](#funding-notice) for details.

Part of **Wilma**, a tool for conducting double materiality assessment and acting on
the results. Wilma helps organisations identify the sustainability topics that
matter most to them, in a participatory way, for ESRS reporting and voluntary
reports according to the voluntary standard (VS) alike.

This repo holds the lexicon service of Wilma. It looks up terms and definitions from several sources and answers requests received via RabbitMQ.

If you just want to run Wilma, the [`wilma-bootstrap`](https://github.com/dinaopt-wilma/wilma-bootstrap) repo sets up the whole stack.

## The Wilma stack

| Repo | Purpose |
|------|---------|
| [`wilma-bootstrap`](https://github.com/dinaopt-wilma/wilma-bootstrap) | Automated setup of the whole stack — start here |
| [`wilma-frontend`](https://github.com/dinaopt-wilma/wilma-frontend) | Web interface |
| [`wilma-backend`](https://github.com/dinaopt-wilma/wilma-backend) | API and data layer |
| [`wilma-ai-service`](https://github.com/dinaopt-wilma/wilma-ai-service) | Optional AI assistance |
| [`wilma-lexservice`](https://github.com/dinaopt-wilma/wilma-lexservice) | Lexicon and definition lookup (this repo) |

## Setup

This project requires Go version 1.25.

Run

```bash
go mod tidy
```

to install the required dependencies.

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

For the Request and Response structure, see [types/messages.go](types/messages.go).

If you wish to implement further data sources, implement the interface defined in [api_interface.go](api/api_interface.go)
into the [api_manager.go](api/api_manager.go) and update this readme.

## Docker

The Dockerfile defines some default env-variables. If you wish to change them,
take a look at the [.env.example](.env.example) to see what's available and specify what you want to override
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
docker run -d -e RABBITMQ_URL="my_url" lexservice
```
## Authors
Wilma was developed at the Westphalian University of Applied Sciences in the research project DiNaOpt4KMU by: 
- Agnes Widera
- Calvin Hünting
- Yannik Knist

## Licence

Copyright © 2024–2027, Westfälische Hochschule; Neidenburger Straße 43,
45897 Gelsenkirchen.

Licensed under the EUPL, Version 1.2 or – as soon as approved by the European
Commission – subsequent versions of the EUPL (the "Licence").

## Funding notice

<img src="docs/funding.png" alt="Kofinanziert von der Europäischen Union / Ministerium für Wirtschaft, Industrie, Klimaschutz und Energie des Landes Nordrhein-Westfalen" width="600">

This research project is supported and co-funded by the European Union and the
State of North Rhine-Westphalia through the "Regio.NRW – Transformation" funding
programme under the EFRE/JTF Programme NRW 2021–2027 (funding reference
EFRE-20600012).

Dieses Forschungsprojekt wird im Rahmen des Förderprogramms „Regio.NRW –
Transformation" des EFRE/JTF-Programms NRW 2021–2027 (Förderkennzeichen
EFRE-20600012) von der Europäischen Union und dem Land Nordrhein-Westfalen
unterstützt und kofinanziert.