"""
Brain Service — Autonomous AI Research Engine Orchestrator

This module implements the Python-based agent that orchestrates:
1. Web scraping via a type-safe gRPC client to the Go crawler service.
2. HTML cleaning via the Rust-based processor module (PyO3).
"""

from __future__ import annotations

import logging
import os

import grpc
from pydantic_ai import Agent

from proto import scraper_pb2, scraper_pb2_grpc

# ---------------------------------------------------------------------------
# Configuration
# ---------------------------------------------------------------------------

CRAWLER_HOST = os.getenv("CRAWLER_HOST", "localhost")
CRAWLER_PORT = os.getenv("CRAWLER_PORT", "50051")

logging.basicConfig(level=logging.INFO, format="%(asctime)s [%(levelname)s] %(message)s")
logger = logging.getLogger(__name__)

# ---------------------------------------------------------------------------
# gRPC client helper — type-safe calls to the Go crawler service
# ---------------------------------------------------------------------------


def scrape_url(url: str) -> str:
    """Call the Go crawler service via gRPC and return the raw HTML.

    Uses type-safe gRPC stubs generated from scraper.proto.
    """
    target = f"{CRAWLER_HOST}:{CRAWLER_PORT}"
    logger.info("Connecting to crawler at %s", target)

    with grpc.insecure_channel(target) as channel:
        stub = scraper_pb2_grpc.ScraperStub(channel)
        request = scraper_pb2.ScrapeRequest(url=url)
        response: scraper_pb2.ScrapeResponse = stub.Scrape(request)

    if response.error:
        raise RuntimeError(f"Crawler error: {response.error}")

    logger.info("Received HTML (status %d, %d bytes)", response.status_code, len(response.html))
    return response.html


# ---------------------------------------------------------------------------
# Rust processor integration — import the PyO3-built module
# ---------------------------------------------------------------------------


def clean_html(raw_html: str) -> str:
    """Clean raw HTML using the Rust processor module.

    Falls back to a simple tag-stripping approach if the Rust module
    is not available (e.g. during development without a compiled .so).
    """
    try:
        import processor  # Rust PyO3 module

        return processor.clean_html(raw_html)
    except ImportError:
        logger.warning("Rust processor module not found — using fallback cleaner")
        import re

        return re.sub(r"<[^>]+>", "", raw_html).strip()


# ---------------------------------------------------------------------------
# PydanticAI Agent
# ---------------------------------------------------------------------------

agent = Agent(
    "openai:gpt-4o",
    system_prompt=(
        "You are an autonomous research assistant. "
        "When asked to research a topic, use the scrape tool to fetch web pages "
        "and return a cleaned summary of the content."
    ),
)


@agent.tool_plain
def scrape(url: str) -> str:
    """Scrape a URL and return cleaned text content."""
    raw_html = scrape_url(url)
    return clean_html(raw_html)


# ---------------------------------------------------------------------------
# Entry point
# ---------------------------------------------------------------------------


def main() -> None:
    """Run the brain agent interactively."""
    logger.info("Brain agent started. Type a research query or 'quit' to exit.")
    while True:
        try:
            query = input("\n> ")
        except (EOFError, KeyboardInterrupt):
            break
        if query.strip().lower() in ("quit", "exit"):
            break
        result = agent.run_sync(query)
        print(f"\n{result.data}")


if __name__ == "__main__":
    main()
