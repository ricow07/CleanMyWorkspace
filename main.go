package main

import (
    "fmt"

    "github.com/Mentor-Paris/CleanMyWorkspace"
    "github.com/ricow07/CleanMyWorkspace/Clean"
)

func main() {
    // On génère le "souk"
    workspace := CleanMyWorkspace.GenererateWorkSpace()

    fmt.Println("Avant nettoyage 🧱 :")
    showWorkSpace(workspace)

    // On nettoie le tout
    workspace = Clean.ClearWorkSpace(workspace)

    fmt.Println("\nAprès nettoyage ✨ :")
    showWorkSpace(workspace)
}

// showWorkSpace affiche le contenu du workspace ligne par ligne
func showWorkSpace(space *[][]*string) {
    for _, row := range *space {
        fmt.Print("|")
        for _, cell := range row {
            if cell == nil {
                fmt.Print("nil|")
            } else {
                fmt.Printf("%s|", *cell)
            }
        }
        fmt.Println()
    }
}
