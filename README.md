# Phrasely

![Phrasely](frontend/static/logo.png)

A personal vocabulary tool for collecting English phrases from real life, with AI-powered curation and a word cloud that grows as you learn.

Production: [getphrasely.com](https://getphrasely.com)

![Word bubble](frontend/static/bubble-preview.png)

## How It Works

1. **Capture** a phrase, sentence fragment, or even a single word you encounter in a podcast, book, movie, article, or conversation.
2. **Curate with AI** to enrich missing context, correct grammar, add clear definitions, attach Merriam-Webster links, and generate useful notes.
3. **Build your vocabulary** by saving curated phrases to your personal collection.
4. **Review and reinforce** in Shuffle mode, which presents one phrase at a time for focused learning.
5. **Visualize your progress** with the Vocabulary Bubble, where the expressions you revisit most often grow larger over time.

The goal is simple: turn interesting words and expressions you hear in everyday life into part of your active vocabulary.

Production runs on private-ingress Google Cloud Run services behind Cloudflare
Tunnel, with PostgreSQL 18 on private-IP Cloud SQL and Phrase Digest on a Cloud
Run Job scheduled daily at 8:30 AM Adelaide time.

## ChatGPT Plugin Flow

The plugin bundles a vocabulary-companion skill with the existing Phrasely MCP app. The skill recognizes the user's intent and chooses the workflow; MCP tools provide authenticated access to the user's phrase collection. Clients that support MCP Apps also receive an inline phrase-choice UI, while other clients keep the numbered conversational fallback.

```mermaid
flowchart TB
    U["User in ChatGPT"] --> P["Phrasely plugin"]
    P --> S["Vocabulary companion skill"]
    S --> I{"User intent"}

    I -->|"Understand / improve"| Q
    Q --> C["Apply learning guidance<br/>Generate final choices"]
    C --> V["render_phrase_choices<br/>Inline Save buttons<br/>No save yet"]
    V --> D{"What next?"}
    D -->|"More"| C
    D -->|"Done"| X["Continue<br/>No save"]

    I -->|"Save now"| E["Prepare final entry locally"]
    V -->|"Click Save"| A
    D -->|"Conversational save"| E
    E --> A

    I -->|"Retrieve / practise"| R

    subgraph MCP["Phrasely MCP tools"]
        Q["explore_phrase<br/>Get learning guidance"]
        V
        A["add_phrase"]
        R["list_phrases<br/>sample_phrases"]
    end

    A --> API["Phrasely API"]
    R --> API
    API --> DB[("PostgreSQL")]
```

## Documentation

- [Database backup usage](docs/database-backups.md) — configuration, connectivity checks, backups, and restore
- [Cloud Run deployments](docs/cloud-run.md) — production architecture, releases, and operations
- [Cloud production architecture](docs/cloud-architecture.md) — topology, ownership, security boundaries, and commissioning record
- [Cloud SQL backup and recovery](docs/cloud-sql-recovery.md) — credentials, backups, restore rehearsal, and rollback
- [docs/local-development.md](docs/local-development.md) — local setup and day-to-day commands
- [docs/frontend-architecture.md](docs/frontend-architecture.md) — frontend/API flow and cookie auth model
- [docs/auth-magic-link.md](docs/auth-magic-link.md) — magic link authentication flow
- [docs/mcp-server.md](docs/mcp-server.md) — MCP server architecture and OAuth 2.1 flow
- [mcp/README.md](mcp/README.md) — running and testing the MCP server locally
