# Project Overview: Go IntelliJ Tutor

## What the project is

Go IntelliJ Tutor is a beginner-focused AI tutor for learning Go while working in IntelliJ IDEA. It helps explain both Go fundamentals and the IDE setup steps that can make starting a Go project confusing.

The tutor is designed to give short, ordered explanations and finish with a small practice question. For current setup details, it can search official Go and JetBrains documentation and link to the sources it used.

## What it helps with

- Finding and selecting a local Go SDK in IntelliJ IDEA
- Understanding `GOROOT` and `GOPATH`, and how they differ
- Creating a Go module and a small `main.go` program
- Running a Go program from IntelliJ IDEA
- Finding the right official documentation when IDE menus or settings differ by version

## Why it matters

Learning a programming language often gets blocked by setup questions before a learner can write much code. This project brings explanations about Go and the IntelliJ workflow together, so a beginner can move from installing the SDK to running a first program in one conversation.

It also encourages active learning. Short steps make setup easier to follow, and practice questions help the learner check whether they understand concepts such as the Go installation root versus a workspace path.

The project demonstrates how an AI agent can combine a focused teaching role with current documentation search. Linking official sources makes answers easier to verify, especially when IntelliJ IDEA changes its menus between versions.

## How it works

The agent is written in Go with Google's Agent Development Kit for Go. A Gemini model handles the conversation, and ADK's built-in Google Search grounding can retrieve documentation during a reply. The agent is instructed to prefer `go.dev` and JetBrains sources, include source links, and label uncertainty about version-specific settings.

The API key is read from the local `.env` file. The tutor explains steps but does not inspect or change IntelliJ IDEA on the user's computer.

## Who it is for

This project is for people who are new to Go, are setting up Go in IntelliJ IDEA, or want a guided path through a small first Go project.

## Project status

This is a local prototype. It needs a Gemini API key with available quota to answer questions. It has not been deployed as a hosted service.

For setup and run commands, see [README.md](README.md).
