# Workers

Current state: scaffolded entrypoints only.

Next implementation steps:
- add Kafka consumers using Sarama consumer groups
- decode upload events
- metadata worker extracts image dimensions + mime + checksum
- thumbnail worker generates `small`, `medium`, `large`
- persist updates to durable repository (Postgres recommended)
