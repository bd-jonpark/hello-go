// hello-go - Sample Go code with intentional defects for static analysis testing
//
// This file contains common Go defects that static analysis tools can detect:
// - SQL Injection
// - Command Injection
// - Path Traversal
// - Hardcoded Credentials
// - Resource Leak
// - Null pointer dereference

package main

import (
	"database/sql"
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
)

// SQL Injection defect
func getUserByName(db *sql.DB, username string) (*sql.Rows, error) {
	// SQLI: User input directly concatenated into SQL query
	query := "SELECT * FROM users WHERE username = '" + username + "'"
	return db.Query(query)
}

// Command Injection defect
func runCommand(userInput string) error {
	// COMMAND_INJECTION: User input passed to shell
	cmd := exec.Command("sh", "-c", "echo "+userInput)
	return cmd.Run()
}

// Path Traversal defect
func readFile(filename string) ([]byte, error) {
	// PATH_TRAVERSAL: User input used in file path without sanitization
	basePath := "/var/data/"
	filePath := basePath + filename
	return ioutil.ReadFile(filePath)
}

// Hardcoded Credentials defect
func connectToDatabase() string {
	// HARDCODED_CREDENTIALS
	dbUser := "admin"
	dbPassword := "secret123"
	dbHost := "localhost"
	return fmt.Sprintf("mysql://%s:%s@%s/mydb", dbUser, dbPassword, dbHost)
}

// Resource Leak defect
func processFile(filename string) (string, error) {
	// RESOURCE_LEAK: File opened but not closed
	file, err := os.Open(filename)
	if err != nil {
		return "", err
	}
	// Missing: defer file.Close()

	data, err := ioutil.ReadAll(file)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// Null pointer dereference
func getValue(data map[string]interface{}) string {
	result := data["key"]
	// NULL_RETURNS: result could be nil
	return result.(string)
}

// Division by zero
func divideByZero(a int) int {
	divisor := 0
	// DIVIDE_BY_ZERO
	return a / divisor
}

// Uninitialized variable
func uninitializedVar() int {
	var x int
	// UNINIT: x is not initialized before use
	return x + 10
}

func main() {
	fmt.Println("hello-go: Static Analysis Test Program")
	fmt.Println("=======================================")
	fmt.Println("This file contains intentional defects for testing.")
	fmt.Println("Program completed successfully.")
}
