package dao

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"go-fiber-with-cloudflare-kv/internal/models"
)

type TodoDAO struct {
	accountID   string
	namespaceID string
	apiToken    string
	baseURL     string
	client      *http.Client
}

func NewTodoDAO() *TodoDAO {
	accountID := os.Getenv("CF_ACCOUNT_ID")
	namespaceID := os.Getenv("CF_KV_NAMESPACE_ID")
	apiToken := os.Getenv("CF_API_TOKEN")

	if accountID == "" || namespaceID == "" || apiToken == "" {
		log.Fatal("Exit <--- Cloudflare credentials not set. Please set CF_ACCOUNT_ID, CF_KV_NAMESPACE_ID, CF_API_TOKEN")
	}

	baseURL := fmt.Sprintf(
		"https://api.cloudflare.com/client/v4/accounts/%s/storage/kv/namespaces/%s",
		accountID, namespaceID,
	)

	log.Printf("Exit <--- Cloudflare KV DAO initialized (Account: %s, Namespace: %s)", accountID, namespaceID)

	return &TodoDAO{
		accountID:   accountID,
		namespaceID: namespaceID,
		apiToken:    apiToken,
		baseURL:     baseURL,
		client:      &http.Client{},
	}
}

func (d *TodoDAO) Create(todo models.Todo) error {
	url := fmt.Sprintf("%s/values/%s", d.baseURL, todo.ID)
	body, _ := json.Marshal(todo)

	log.Printf("Enter ---> Creating Todo ID=%s", todo.ID)

	req, err := http.NewRequest(http.MethodPut, url, bytes.NewBuffer(body))
	if err != nil {
		log.Printf("Exit <--- [DAO] Error creating request for Todo %s: %v", todo.ID, err)
		return err
	}
	req.Header.Set("Authorization", "Bearer "+d.apiToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := d.client.Do(req)
	if err != nil {
		log.Printf("Exit <--- [DAO] Error creating Todo %s: %v", todo.ID, err)
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		b, _ := io.ReadAll(resp.Body)
		log.Printf("Exit <--- Cloudflare KV error creating Todo %s: %s", todo.ID, string(b))
		return fmt.Errorf("Cloudflare KV error: %s", string(b))
	}

	log.Printf("Exit <--- Created Todo %s successfully", todo.ID)
	return nil
}

func (d *TodoDAO) Get(id string) (models.Todo, bool) {
	url := fmt.Sprintf("%s/values/%s", d.baseURL, id)

	log.Printf("Enter ---> Fetching Todo ID=%s", id)

	req, _ := http.NewRequest(http.MethodGet, url, nil)
	req.Header.Set("Authorization", "Bearer "+d.apiToken)

	resp, err := d.client.Do(req)
	if err != nil {
		log.Printf("Exit <--- [DAO] Error fetching Todo %s: %v", id, err)
		return models.Todo{}, false
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		log.Printf("Exit <--- Todo %s not found (status=%d)", id, resp.StatusCode)
		return models.Todo{}, false
	}

	var todo models.Todo
	if err := json.NewDecoder(resp.Body).Decode(&todo); err != nil {
		log.Printf("Exit <--- Error decoding Todo %s: %v", id, err)
		return models.Todo{}, false
	}

	log.Printf("Exit <--- Retrieved Todo ID=%s", id)
	return todo, true
}

func (d *TodoDAO) List() ([]models.Todo, error) {
	url := fmt.Sprintf("%s/keys", d.baseURL)
	log.Println("Enter ---> Listing all Todos")

	req, _ := http.NewRequest(http.MethodGet, url, nil)
	req.Header.Set("Authorization", "Bearer "+d.apiToken)

	resp, err := d.client.Do(req)
	if err != nil {
		log.Printf("Exit <--- Error listing Todos: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		Result []struct {
			Name string `json:"name"`
		} `json:"result"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Printf("Exit <---Error decoding Todos list: %v", err)
		return nil, err
	}

	todos := []models.Todo{}
	for _, item := range result.Result {
		todo, ok := d.Get(item.Name)
		if ok {
			todos = append(todos, todo)
		}
	}

	log.Printf("Exit <--- Retrieved %d Todos", len(todos))
	return todos, nil
}

func (d *TodoDAO) Delete(id string) error {
	url := fmt.Sprintf("%s/values/%s", d.baseURL, id)
	log.Printf("Enter ---> Deleting Todo ID=%s", id)

	req, _ := http.NewRequest(http.MethodDelete, url, nil)
	req.Header.Set("Authorization", "Bearer "+d.apiToken)

	resp, err := d.client.Do(req)
	if err != nil {
		log.Printf("Exit <--- [DAO] Error deleting Todo %s: %v", id, err)
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		b, _ := io.ReadAll(resp.Body)
		log.Printf("Exit <--- Cloudflare KV delete error for Todo %s: %s", id, string(b))
		return fmt.Errorf("Cloudflare KV delete error: %s", string(b))
	}

	log.Printf("Exit <--- Deleted Todo ID=%s successfully", id)
	return nil
}
