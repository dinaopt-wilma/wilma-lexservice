# Third-Party Notices

The Wilma LexService depends on third-party components. This file lists those
components and their licenses. The licenses below apply to the third-party
components only, not to Wilma itself (see LICENSE).

Each module ships its own license file, retrieved during build; those files
contain the authoritative copyright notices.

## Dependencies

| Module | License |
| --- | --- |
| `github.com/PuerkitoBio/goquery` | BSD-3-Clause |
| `github.com/Shieldine/go-wiktionary-parser` | Apache-2.0 |
| `github.com/joho/godotenv` | MIT |
| `github.com/patrickmn/go-cache` | MIT |
| `github.com/rabbitmq/amqp091-go` | BSD-2-Clause (dual-licensed with MPL-2.0) |
| `github.com/andybalholm/cascadia` | BSD-3-Clause |
| `github.com/richardlehane/mscfb` | MIT |
| `github.com/richardlehane/msoleps` | MIT |
| `github.com/tiendc/go-deepcopy` | MIT |
| `github.com/xuri/efp` | BSD-3-Clause |
| `github.com/xuri/excelize/v2` | BSD-3-Clause |
| `github.com/xuri/nfp` | BSD-3-Clause |
| `golang.org/x/crypto` | BSD-3-Clause |
| `golang.org/x/net` | BSD-3-Clause |
| `golang.org/x/text` | BSD-3-Clause |

`amqp091-go` is dual-licensed; this project relies on it under BSD-2-Clause.

## External services and content

Not bundled; accessed over the network at runtime.

| Service | License / terms |
| --- | --- |
| RabbitMQ | MPL-2.0 |
| Wiktionary | Content licensed under CC BY-SA 3.0 / GFDL |

Content retrieved from Wiktionary remains subject to its own license terms.
Operators who store or redistribute such content should observe the attribution
and share-alike conditions of CC BY-SA.

## Corrections

If a component is listed incorrectly or is missing, please open an issue.
