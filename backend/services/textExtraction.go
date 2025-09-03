package services

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
)

// The URL of your Python microservice. This should be a configurable value.
// In Docker Compose, this would be "http://python-extractor:5000"
// For local testing, it might be "http://localhost:5000"
const pythonServiceURL = "http://localhost:5000/extract_text"

func fileTextExtraction(filePath string) (string, error) {

	file, err := os.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", filepath.Base(filePath))
	if err != nil {
		return "", fmt.Errorf("failed to create form file: %w", err)
	}

	_, err = io.Copy(part, file)
	if err != nil {
		return "", fmt.Errorf("failed to copy file content: %w", err)
	}
	writer.Close()

	req, err := http.NewRequest("POST", pythonServiceURL, body)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("python service returned a non-200 status code: %d", resp.StatusCode)
	}

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	// 11. Parse the JSON response
	// The Python service returns a JSON object like {"extracted_text": "..."}.
	// We'll use a simple approach here, but for production, use a struct and json.Unmarshal.
	// For example:
	// var result struct { ExtractedText string `json:"extracted_text"` }
	// json.Unmarshal(responseBody, &result)
	// return result.ExtractedText, nil
	
	// A simpler way for this example: find the text between quotes
	// This is NOT robust and should be replaced with `json.Unmarshal` in a real application.
	// For production, create a struct and unmarshal the JSON.
	
	// Let's create a quick and dirty way to parse.
	// In a real application, you would use `json.Unmarshal`.
	var extractedText string
	// For simplicity, let's assume the response is well-formed JSON
	// and extract the value for "extracted_text"
	// THIS IS NOT a robust JSON parser!
	
	// Let's do it the correct way:
	var responseData struct {
		ExtractedText string `json:"extracted_text"`
		Error         string `json:"error"`
	}
	
	if err := json.Unmarshal(responseBody, &responseData); err != nil {
		return "", fmt.Errorf("failed to unmarshal JSON response: %w", err)
	}
	
	if responseData.Error != "" {
		return "", fmt.Errorf("error from python service: %s", responseData.Error)
	}

	return responseData.ExtractedText, nil
}

// func linkTextExtraction(){
	
// }