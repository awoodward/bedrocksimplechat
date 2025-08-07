package main

import (
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime"
	"github.com/joho/godotenv"
)

// Message represents a chat message
type Message struct {
	Content   string
	IsUser    bool
	Timestamp time.Time
}

// PageData holds the data for template rendering
type PageData struct {
	Messages []Message
}

// BedrockRequest represents the request payload for Claude
type BedrockRequest struct {
	AnthropicVersion string           `json:"anthropic_version"`
	Messages         []BedrockMessage `json:"messages"`
	MaxTokens        int              `json:"max_tokens"`
	Temperature      float64          `json:"temperature"`
}

type BedrockMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// BedrockResponse represents the response from Claude
type BedrockResponse struct {
	Content []struct {
		Text string `json:"text"`
	} `json:"content"`
}

var (
	messages []Message
	tmpl     *template.Template
	bedrock  *bedrockruntime.Client
)

func init() {
	// Load environment variables from .env file
	err := godotenv.Load()
	if err != nil {
		log.Printf("Warning: Error loading .env file: %v", err)
		log.Println("Continuing with system environment variables...")
	}

	// Parse the HTML template
	tmpl, err = template.ParseFiles("templates/chat.html")
	if err != nil {
		log.Fatal("Error parsing template:", err)
	}

	// Initialize AWS Bedrock client with environment variables
	awsRegion := os.Getenv("AWS_REGION")
	if awsRegion == "" {
		awsRegion = "us-east-1" // Default region
		log.Printf("AWS_REGION not set, using default: %s", awsRegion)
	}

	awsAccessKeyID := os.Getenv("AWS_ACCESS_KEY_ID")
	awsSecretAccessKey := os.Getenv("AWS_SECRET_ACCESS_KEY")

	if awsAccessKeyID == "" || awsSecretAccessKey == "" {
		log.Fatal("AWS credentials not found. Please set AWS_ACCESS_KEY_ID and AWS_SECRET_ACCESS_KEY in .env file")
	}

	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithRegion(awsRegion),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
			awsAccessKeyID,
			awsSecretAccessKey,
			"", // session token (optional)
		)),
	)
	if err != nil {
		log.Fatal("Error loading AWS config:", err)
	}

	bedrock = bedrockruntime.NewFromConfig(cfg)
	log.Printf("AWS Bedrock client initialized for region: %s", awsRegion)
}

// callBedrock sends a message to AWS Bedrock and returns the response
func callBedrock(userMessage string) (string, error) {
	// Get model ID from environment variable or use default
	modelID := os.Getenv("BEDROCK_MODEL_ID")
	if modelID == "" {
		modelID = "anthropic.claude-3-haiku-20240307-v1:0" // Default model
	}

	// Prepare the request payload for Claude
	request := BedrockRequest{
		AnthropicVersion: "bedrock-2023-05-31",
		Messages: []BedrockMessage{
			{
				Role:    "user",
				Content: userMessage,
			},
		},
		MaxTokens:   1000,
		Temperature: 0.7,
	}

	// Marshal the request to JSON
	requestBody, err := json.Marshal(request)
	if err != nil {
		return "", fmt.Errorf("error marshaling request: %w", err)
	}

	// Call Bedrock
	input := &bedrockruntime.InvokeModelInput{
		ModelId:     aws.String(modelID),
		ContentType: aws.String("application/json"),
		Body:        requestBody,
	}

	result, err := bedrock.InvokeModel(context.TODO(), input)
	if err != nil {
		return "", fmt.Errorf("error calling Bedrock: %w", err)
	}

	// Parse the response
	var response BedrockResponse
	err = json.Unmarshal(result.Body, &response)
	if err != nil {
		return "", fmt.Errorf("error unmarshaling response: %w", err)
	}

	if len(response.Content) == 0 {
		return "I'm sorry, I couldn't generate a response.", nil
	}

	return response.Content[0].Text, nil
}

// chatHandler handles the main chat page
func chatHandler(w http.ResponseWriter, r *http.Request) {
	data := PageData{
		Messages: messages,
	}

	err := tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, "Error rendering template", http.StatusInternalServerError)
		log.Printf("Template error: %v", err)
	}
}

// sendHandler handles sending messages
func sendHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	// Get the user's message
	userMessage := strings.TrimSpace(r.FormValue("message"))
	if userMessage == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	// Add user message to chat history
	messages = append(messages, Message{
		Content:   userMessage,
		IsUser:    true,
		Timestamp: time.Now(),
	})

	// Call Bedrock to get AI response
	botResponse, err := callBedrock(userMessage)
	if err != nil {
		log.Printf("Error calling Bedrock: %v", err)
		botResponse = "I'm sorry, I encountered an error processing your message. Please try again."
	}

	// Add bot response to chat history
	messages = append(messages, Message{
		Content:   botResponse,
		IsUser:    false,
		Timestamp: time.Now(),
	})

	// Redirect back to chat page
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func main() {
	// Set up routes
	http.HandleFunc("/", chatHandler)
	http.HandleFunc("/send", sendHandler)

	// Get port from environment variable or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	port = ":" + port

	// Start the server
	fmt.Printf("Starting server on http://localhost%s\n", port)
	log.Fatal(http.ListenAndServe(port, nil))
}
