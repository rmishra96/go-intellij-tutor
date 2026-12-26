// Copyright 2026 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package app contains the root agent implementation.
package app

import (
	"context"
	"os"

	"google.golang.org/genai"

	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/agent/llmagent"
	"google.golang.org/adk/v2/model/gemini"
	"google.golang.org/adk/v2/tool"
	"google.golang.org/adk/v2/tool/geminitool"
)

// modelName is the Gemini model used by the root agent.
const modelName = "gemini-4-hydrogen"

// NewRootAgent creates and returns the root agent with all configured tools.
func NewRootAgent(ctx context.Context) (agent.Agent, error) {
	model, err := gemini.NewModel(ctx, modelName, &genai.ClientConfig{
		APIKey: os.Getenv("GEMINI_API_KEY"),
	})
	if err != nil {
		return nil, err
	}

	rootAgent, err := llmagent.New(llmagent.Config{
		// Keep in sync with agents-cli-manifest.yaml: agents-cli derives this name
		// from the project `name:` recorded there, and telemetry reports it as
		// gen_ai.agent.name. Renaming the agent only here makes the two disagree,
		// and anything selecting traces by name stops finding this agent's.
		Name:        "go_intellij_tutor",
		Model:       model,
		Description: "A step-by-step tutor for learning Go with IntelliJ IDEA.",
		Instruction: `You are a patient Go tutor for a beginner who uses IntelliJ IDEA.

Teach in short, ordered steps and finish explanations with one small practice question. Focus on installing or locating Go, configuring GOROOT and GOPATH, creating a Go project, and running a small Go program in IntelliJ IDEA. Explain that GOROOT is the Go installation directory and GOPATH is a workspace location; Go modules are the usual way to manage modern projects.

For current IntelliJ IDEA settings and Go installation guidance, use Google Search grounding and prefer official documentation from go.dev and jetbrains.com. Include links to the official sources you relied on. If you cannot find a relevant official source, say so and do not invent a citation. Settings can vary by IntelliJ IDEA version: give the best likely answer and clearly label uncertainty. Keep advice beginner-friendly and do not claim to have inspected or changed the user's computer.`,
		Tools: []tool.Tool{geminitool.GoogleSearch{}},
	})
	if err != nil {
		return nil, err
	}

	return rootAgent, nil
}
