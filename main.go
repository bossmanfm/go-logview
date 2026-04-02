package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	follow := flag.Bool("f", false, "Follow file")
	tail := flag.Int("n", 50, "Number of lines")
	grep := flag.String("g", "", "Filter pattern")
	flag.Parse()
	
	if flag.NArg() < 1 {
		fmt.Println("Usage: go-logview <file> [options]")
		fmt.Println("\nOptions:")
		flag.PrintDefaults()
		os.Exit(1)
	}
	
	filename := flag.Arg(0)
	
	file, err := os.Open(filename)
	if err != nil {
		fmt.Printf("❌ Error: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()
	
	if *follow {
		followFile(file, *grep)
	} else {
		viewLines(file, *tail, *grep)
	}
}

func viewLines(file *os.File, n int, pattern string) {
	scanner := bufio.NewScanner(file)
	lines := []string{}
	
	for scanner.Scan() {
		line := scanner.Text()
		if pattern == "" || strings.Contains(line, pattern) {
			lines = append(lines, line)
		}
	}
	
	start := 0
	if len(lines) > n {
		start = len(lines) - n
	}
	
	for _, line := range lines[start:] {
		fmt.Println(line)
	}
}

func followFile(file *os.File, pattern string) {
	scanner := bufio.NewScanner(file)
	
	// Skip to end first
	for scanner.Scan() {
	}
	
	fmt.Println("👀 Following... (Ctrl+C to exit)")
	
	for {
		for scanner.Scan() {
			line := scanner.Text()
			if pattern == "" || strings.Contains(line, pattern) {
				fmt.Println(line)
			}
		}
		
		// Reset scanner for more data
		file.Seek(0, 1)
		
		// Small delay
		select {}
	}
}
