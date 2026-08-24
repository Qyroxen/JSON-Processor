package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: json-processor <file.json> [pretty|keys]")
		os.Exit(1)
	}
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var v interface{}
	if err := json.Unmarshal(data, &v); err != nil {
		fmt.Fprintln(os.Stderr, "invalid json:", err)
		os.Exit(1)
	}
	mode := "pretty"
	if len(os.Args) > 2 {
		mode = os.Args[2]
	}
	switch mode {
	case "pretty":
		b, _ := json.MarshalIndent(v, "", "  ")
		fmt.Println(string(b))
	case "keys":
		if m, ok := v.(map[string]interface{}); ok {
			keys := make([]string, 0, len(m))
			for k := range m {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				fmt.Println(k)
			}
		} else {
			fmt.Println("not an object")
		}
	default:
		fmt.Println("unknown mode:", mode)
		os.Exit(1)
	}
}
