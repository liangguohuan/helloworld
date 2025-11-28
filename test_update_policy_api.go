package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

func main() {
	// 1. Login to get token
	token := login("afford@163.com", "123456")
	if token == "" {
		fmt.Println("Login failed")
		os.Exit(1)
	}
	fmt.Println("Login successful")

	// 2. Add a test policy
	addPolicy(token, "test_sub", "test_obj", "test_act")
	fmt.Println("Added test policy")

	// 3. Update the policy
	updatePolicy(token, "test_sub", "test_obj", "test_act", "new_sub", "new_obj", "new_act")
	fmt.Println("Updated test policy")

	// 4. Verify the update
	policies := getPolicies(token)
	found := false
	for _, p := range policies {
		if p["subject"] == "new_sub" && p["object"] == "new_obj" && p["action"] == "new_act" {
			found = true
			break
		}
	}

	if found {
		fmt.Println("SUCCESS: Policy updated correctly")
	} else {
		fmt.Println("FAILURE: Updated policy not found")
		fmt.Printf("Current policies: %v\n", policies)
	}

	// Cleanup
	deletePolicy(token, "new_sub", "new_obj", "new_act")
}

func login(email, password string) string {
	data := map[string]string{"email": email, "password": password}
	jsonData, _ := json.Marshal(data)
	resp, err := http.Post("http://localhost:8000/v1/users/login", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Println("Login error:", err)
		return ""
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)

	if data, ok := result["data"].(map[string]interface{}); ok {
		return data["token"].(string)
	}
	return ""
}

func addPolicy(token, sub, obj, act string) {
	data := map[string]string{"subject": sub, "object": obj, "action": act}
	callAPI(token, "POST", "http://localhost:8000/v1/permissions/policies", data)
}

func updatePolicy(token, oldSub, oldObj, oldAct, newSub, newObj, newAct string) {
	data := map[string]string{
		"old_subject": oldSub, "old_object": oldObj, "old_action": oldAct,
		"new_subject": newSub, "new_object": newObj, "new_action": newAct,
	}
	callAPI(token, "PUT", "http://localhost:8000/v1/permissions/policies", data)
}

func deletePolicy(token, sub, obj, act string) {
	// url := fmt.Sprintf("http://localhost:8000/v1/permissions/policies?subject=%s&object=%s&action=%s", sub, obj, act)
	callAPI(token, "DELETE", "http://localhost:8000/v1/permissions/policies", map[string]string{"subject": sub, "object": obj, "action": act})
}

func getPolicies(token string) []map[string]string {
	req, _ := http.NewRequest("GET", "http://localhost:8000/v1/permissions/policies", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)

	var policies []map[string]string
	if data, ok := result["data"].(map[string]interface{}); ok {
		if pols, ok := data["policies"].([]interface{}); ok {
			for _, p := range pols {
				if pm, ok := p.(map[string]interface{}); ok {
					policies = append(policies, map[string]string{
						"subject": pm["subject"].(string),
						"object":  pm["object"].(string),
						"action":  pm["action"].(string),
					})
				}
			}
		}
	}
	return policies
}

func callAPI(token, method, url string, data interface{}) {
	jsonData, _ := json.Marshal(data)
	req, _ := http.NewRequest(method, url, bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("%s error: %v\n", method, err)
		return
	}
	defer resp.Body.Close()
	// body, _ := io.ReadAll(resp.Body)
	// fmt.Printf("%s response: %s\n", method, string(body))
}
