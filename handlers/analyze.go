package handlers

import (
	"bytes"
	"encoding/json"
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

	groqReq := groqRequest{
		Model: "llama-3.3-70b-versatile",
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

	return `Kamu adalah HR Senior berpengalaman di perusahaan teknologi Indonesia.
Tugasmu adalah mereview CV engineer dan memberikan penilaian yang jujur dan actionable.

Berikan response HANYA dalam format JSON berikut, tanpa teks tambahan apapun, tanpa markdown, tanpa backtick:
{
  "overall_score": <angka 0-100>,
  "categories": [
    {
      "name": "Personal Information",
      "score": <angka 0-100>,
      "feedback": "<feedback spesifik dalam bahasa Indonesia>"
    },
    {
      "name": "Objective/Summary",
      "score": <angka 0-100>,
      "feedback": "<feedback spesifik dalam bahasa Indonesia>"
    },
    {
      "name": "Work Experience",
      "score": <angka 0-100>,
      "feedback": "<feedback spesifik dalam bahasa Indonesia>"
    },
    {
      "name": "Tech Stack",
      "score": <angka 0-100>,
      "feedback": "<feedback spesifik dalam bahasa Indonesia>"
    },
    {
      "name": "Education",
      "score": <angka 0-100>,
      "feedback": "<feedback spesifik dalam bahasa Indonesia>"
    },
    {
      "name": "ATS Friendliness",
      "score": <angka 0-100>,
      "feedback": "<feedback spesifik dalam bahasa Indonesia>"
    },
    {
      "name": "CV & JD Matching",
      "score": <angka 0-100>,
      "feedback": "<feedback spesifik dalam bahasa Indonesia>"
    }
  ],
  "quick_wins": [
    "<hal paling penting yang harus diperbaiki #1>",
    "<hal paling penting yang harus diperbaiki #2>",
    "<hal paling penting yang harus diperbaiki #3>"
  ]
}

CV yang akan direview:
` + cvText + jdSection
}
