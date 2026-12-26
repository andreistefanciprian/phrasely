# Living Vocabulary

![Living Vocabulary](frontend/static/living-vocabulary-logo.png)

A personal vocabulary tool for collecting English phrases from real life, with AI-powered curation and a word cloud that grows as you learn.

Production: [livingvocabulary.com](https://livingvocabulary.com)

Vocabulary Buddy connects ChatGPT to the private collection at
`https://mcp.livingvocabulary.com/mcp`.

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

The Vocabulary Buddy public plugin package bundles a vocabulary-companion skill
and declares the production Vocabulary Buddy MCP server directly. The skill
recognizes the user's intent and chooses the workflow; MCP tools provide
authenticated access to the user's Living Vocabulary collection. Clients that
support MCP Apps also receive an inline phrase-choice UI, while other clients
keep the numbered conversational fallback.

```mermaid
flowchart TB
    U["User in ChatGPT"] --> P["Vocabulary Buddy plugin"]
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

    subgraph MCP["Vocabulary Buddy MCP tools"]
        Q["explore_phrase<br/>Get learning guidance"]
        V
        A["add_phrase"]
        R["list_phrases<br/>sample_phrases"]
    end

    A --> API["Living Vocabulary API"]
    R --> API
    API --> DB[("PostgreSQL")]
```

## Documentation

- [Domain migration runbook](docs/domain-migration.md) — temporary cutover, verification, rollback, and cleanup procedure
- [Cloud Run deployments](docs/cloud-run.md) — production architecture, releases, and operations
- [Cloud production architecture](docs/cloud-architecture.md) — topology, ownership, security boundaries, and commissioning record
- [Cloud SQL runbook](docs/cloud-sql-runbook.md) — WARP access, reports, and logical backups
- [docs/local-development.md](docs/local-development.md) — local setup and day-to-day commands
- [docs/frontend-architecture.md](docs/frontend-architecture.md) — frontend/API flow and cookie auth model
- [docs/auth-magic-link.md](docs/auth-magic-link.md) — magic-link and reviewer web sign-in
- [docs/mcp-server.md](docs/mcp-server.md) — MCP server architecture and OAuth 2.1 flow
- [docs/plugin-publication.md](docs/plugin-publication.md) — Vocabulary Buddy public submission, review, publication, and upgrade runbook
- [mcp/README.md](mcp/README.md) — running and testing the MCP server locally
- [plugins/vocabulary-buddy/README.md](plugins/vocabulary-buddy/README.md) — public plugin package, validation, and release lifecycle
