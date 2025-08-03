package main

import (
    "fmt"
    "os"
    "os/exec"
)

func main() {
    _, err := exec.LookPath("curl")
    if err != nil {
        fmt.Println("curl not in PATH")
        os.Exit(1)
    }

    apiKey := os.Getenv("API_KEY")
    if apiKey == "" {
        panic("Missing")
    }

    fmt.Println("App logic here...")
}
