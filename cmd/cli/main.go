package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"indexvault/internal/service"
)

func main() {
	svc := service.New()
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("IndexVault CLI")
	fmt.Println("Commands: insert, search, delete, list, stats, clear, export, import, quit")
	for {
		fmt.Print("> ")
		line, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		switch strings.ToLower(fields[0]) {
		case "insert":
			fmt.Print("Key: ")
			key, _ := reader.ReadString('\n')
			fmt.Print("Name: ")
			name, _ := reader.ReadString('\n')
			fmt.Print("Data: ")
			data, _ := reader.ReadString('\n')
			r, err := svc.Insert(strings.TrimSpace(key), strings.TrimSpace(name), strings.TrimSpace(data))
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("Inserted %s at location %d\n", r.Key, r.Location)
			}
		case "search":
			fmt.Print("Key: ")
			key, _ := reader.ReadString('\n')
			r, location, err := svc.Lookup(strings.TrimSpace(key))
			if err != nil {
				fmt.Println("Not found")
			} else {
				fmt.Printf("%s | %s | %s | location=%d\n", r.Key, r.Name, r.Data, location)
			}
		case "delete":
			fmt.Print("Key: ")
			key, _ := reader.ReadString('\n')
			r, err := svc.Delete(strings.TrimSpace(key))
			if err != nil {
				fmt.Println("Not found")
			} else {
				fmt.Printf("Deleted %s\n", r.Key)
			}
		case "list":
			for _, r := range svc.Records() {
				fmt.Printf("%d | %s | %s | %s | location=%d\n", r.ID, r.Key, r.Name, r.Data, r.Location)
			}
			count, capacity, load := svc.IndexMetrics()
			fmt.Printf("Count=%d Capacity=%d Load=%.2f\n", count, capacity, load)
		case "stats":
			fmt.Printf("%+v\n", svc.Stats())
		case "clear":
			if err := svc.Clear(); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Index cleared")
			}
		case "export":
			fmt.Print("Path: ")
			path, _ := reader.ReadString('\n')
			if err := svc.ExportCSV(strings.TrimSpace(path)); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Exported")
			}
		case "import":
			fmt.Print("Path: ")
			path, _ := reader.ReadString('\n')
			n, err := svc.ImportCSV(strings.TrimSpace(path))
			fmt.Printf("Imported %d records", n)
			if err != nil {
				fmt.Println("; error:", err)
			} else {
				fmt.Println()
			}
		case "quit", "exit":
			return
		default:
			fmt.Println("Unknown command")
		}
	}
}
