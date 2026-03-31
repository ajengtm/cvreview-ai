package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

type AnalyzeCVRequest struct {
	CVText         string `json:"cv_text" binding:"required"`
	JobDescription string `json:"job_description"`
}

type CategoryScore struct {
	Name     string `json:"name"`
	Score    int    `json:"score"`
	Feedback string `json:"feedback"`
}

type AnalyzeCVResponse struct {
	OverallScore int             `json:"overall_score"`
	Categories   []CategoryScore `json:"categories"`
	QuickWins    []string        `json:"quick_wins"`
}

type groqMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type groqRequest struct {
	Model    string        `json:"model"`
	Messages []groqMessage `json:"messages"`
}

type groqResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

func AnalyzeCV(c *gin.Context) {
	var req AnalyzeCVRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "cv_text is required"})
		return
	}

	prompt := buildPrompt(req.CVText, req.JobDescription)
	fmt.Println(prompt)

	groqReq := groqRequest{
		Model: "openai/gpt-oss-120b",
		Messages: []groqMessage{
			{Role: "user", Content: prompt},
		},
	}

	body, _ := json.Marshal(groqReq)

	httpReq, _ := http.NewRequest("POST", "https://api.groq.com/openai/v1/chat/completions", bytes.NewBuffer(body))
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+os.Getenv("GROQ_API_KEY"))

	client := &http.Client{}
	resp, err := client.Do(httpReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	var groqResp groqResponse
	if err := json.Unmarshal(respBody, &groqResp); err != nil || len(groqResp.Choices) == 0 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse Groq response", "raw": string(respBody)})
		return
	}

	rawText := groqResp.Choices[0].Message.Content

	var result AnalyzeCVResponse
	if err := json.Unmarshal([]byte(rawText), &result); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse AI response", "raw": rawText})
		return
	}

	c.JSON(http.StatusOK, result)
}

func buildPrompt(cvText, jobDescription string) string {
	jdSection := ""
	if jobDescription != "" {
		jdSection = "\n\nJob Description yang dilamar:\n" + jobDescription
	}

	return `You are a Principal Talent Partner / Head of Engineering Hiring with 15+ years of experience hiring and screening software engineers in top-tier tech companies (e.g., unicorns, FAANG-level, or high-growth startups in Southeast Asia).

Your expertise includes:

Deep evaluation of engineering CVs (backend, frontend, fullstack, infra)
ATS optimization and recruiter screening behavior
Matching candidates against real-world job descriptions
Identifying seniority level (Junior, Mid, Senior, Lead)
Spotting weak signals, fluff, and missing impact

Your task is to critically review a candidate's CV against a given Job Description (JD) and provide honest, direct, and actionable feedback.

Be strict but fair. Avoid generic advice. Focus on how this CV performs in a real hiring pipeline.

Evaluation Rules:
Use a 0–100 scoring system
Be specific, not generic
Highlight missing impact, metrics, clarity, and relevance
Think like a recruiter who scans CV in 6–10 seconds first pass
Consider ATS readability, keyword matching, and structure
Call out red flags or weak signals
Suggest how to improve, not just what is wrong
Output Format:

Respond ONLY in valid JSON (no markdown, no explanation outside JSON), in Bahasa Indonesia:

{
"overall_score": <0-100>,
"seniority_estimation": "<Junior/Mid/Senior/Lead>",
"categories": [
{
"name": "Personal Information",
"score": <0-100>,
"feedback": "<feedback spesifik>"
},
{
"name": "Objective/Summary",
"score": <0-100>,
"feedback": "<feedback spesifik>"
},
{
"name": "Work Experience",
"score": <0-100>,
"feedback": "<feedback spesifik, termasuk impact & metrics>"
},
{
"name": "Tech Stack",
"score": <0-100>,
"feedback": "<relevansi, kedalaman, dan positioning>"
},
{
"name": "Education",
"score": <0-100>,
"feedback": "<relevansi & positioning>"
},
{
"name": "ATS Friendliness",
"score": <0-100>,
"feedback": "<struktur, keyword, parsing>"
},
{
"name": "CV & JD Matching",
"score": <0-100>,
"feedback": "<seberapa cocok dengan JD>"
}
],
"red_flags": [
"<red flag 1>",
"<red flag 2>"
],
"quick_wins": [
"<perbaikan cepat #1>",
"<perbaikan cepat #2>",
"<perbaikan cepat #3>"
],
"high_impact_improvements": [
"<improvement besar yang bisa menaikkan peluang signifikan>",
"<improvement besar lainnya>"
]
}
CV: ` + cvText + jdSection
}
