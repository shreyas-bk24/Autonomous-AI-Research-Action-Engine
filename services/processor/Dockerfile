FROM rust:1.77-slim AS builder

WORKDIR /app
RUN apt-get update && apt-get install -y python3-dev && rm -rf /var/lib/apt/lists/*
COPY Cargo.toml ./
COPY src ./src
RUN cargo build --release

FROM python:3.12-slim
COPY --from=builder /app/target/release/libprocessor.so /usr/local/lib/python3.12/site-packages/processor.so
CMD ["python3", "-c", "import processor; print('Processor module loaded successfully')"]
