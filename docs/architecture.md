# Architecture

## Components

- **API (Gin)**: accepts uploads, auth requests, and file queries
- **Local storage**: stores originals and thumbnails; can be swapped with S3 later
- **Kafka (KRaft mode)**: async event bus without ZooKeeper
- **Metadata consumers**: extract file metadata from uploaded image
- **Thumbnail consumers**: generate small/medium/large thumbnails
- **Prometheus**: scrapes API, host, Kafka, and Postgres metrics
- **Grafana**: dashboards
- **Node Exporter**: host metrics
- **Kafka Exporter**: Kafka metrics
- **Postgres Exporter**: Postgres metrics

## Kafka topics

- `metadata`
- `thumbnail-generation`

## Worker model

- You can run **multiple metadata workers** and **multiple thumbnail workers**.
- Workers in the same Kafka consumer group share load across messages.
- A single event is processed by one worker instance in a group.
- If you want one uploaded file to fan out into more parallel thumbnail work, split it into separate per-size jobs/events.

## Thumbnail sizes

- `small`
- `medium`
- `large`
