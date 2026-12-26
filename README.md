# Go IntelliJ Tutor

A beginner friendly Go tutor built with the Google Agent Development Kit (ADK) for Go. It explains Go setup and project workflows in IntelliJ IDEA, and can search official Go and JetBrains documentation for current guidance.

## Requirements

- Go 1.26.10 or later
- `uv` to install Agents CLI
- A Gemini API key from [Google AI Studio](https://aistudio.google.com/apikey), with available API quota
- Internet access for Gemini and Google Search grounding

Run all commands below from this project directory.

## 1. Install Agents CLI

If `agents-cli` is not already installed, run:

```powershell
uv tool install google-agents-cli
```

If the command is not found afterward, open a new terminal and try again.

## 2. Configure the Gemini API key

If `.env` does not exist yet, create it from the example:

```powershell
Copy-Item .env.example .env
```

Edit `.env` and replace `your-api-key-here` with your Google AI Studio key:

```dotenv
GEMINI_API_KEY=your-api-key-here
```

Keep the Vertex AI variables commented out for this setup. `.env` is ignored by Git; don’t paste the key into source code or commit it.

## 3. Install Go dependencies

```powershell
agents-cli install
```

This downloads the Go modules used by the agent.

## 4. Ask the tutor one question

```powershell
agents-cli run "How do I set a local GOROOT in IntelliJ IDEA?"
```

Try another prompt, for example:

```powershell
agents-cli run "Explain GOROOT and GOPATH, then give me a practice question."
```

## 5. Open the interactive playground

Start the local chat UI:

```powershell
agents-cli playground --port 8501
```

Open [http://127.0.0.1:8501/ui/](http://127.0.0.1:8501/ui/) in a browser. Press `Ctrl+C` in the terminal to stop the server.

## Build the Go project

To compile the project without starting the agent:

```powershell
go build ./...
```

## Troubleshooting

- **`agents-cli` is not recognized:** install it with `uv tool install google-agents-cli`, then open a new terminal.
- **The agent reports a Gemini API 429 or quota error:** check the API key’s quota and billing in Google AI Studio, then retry after quota is available.
- **The agent cannot reach Gemini:** check internet access and confirm `GEMINI_API_KEY` is set in `.env`.
- **The CLI says it is using Vertex AI:** comment out `GOOGLE_GENAI_USE_VERTEXAI`, `GOOGLE_CLOUD_PROJECT`, and `GOOGLE_CLOUD_LOCATION` in `.env` for this API key setup.
