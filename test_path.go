package main

import (
    "fmt"
    "path/filepath"
    "runtime"
)

func main() {
    _, filename, _, _ := runtime.Caller(0)
    root := filepath.Dir(filepath.Dir(filename))
    fmt.Println("Runtime caller filename:", filename)
    fmt.Println("Root directory:", root)
    
    relativePath := "../web/admin/index.html"
    filePath := filepath.Join(root, relativePath)
    fmt.Println("Full file path:", filePath)
    
    // Check if file exists
    if _, err := filepath.Abs(filePath); err != nil {
        fmt.Println("Error getting absolute path:", err)
    } else {
        fmt.Println("File should be at:", filePath)
    }
}
