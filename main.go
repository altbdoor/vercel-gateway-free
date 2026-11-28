package main

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"flag"
	"fmt"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
)

type ModelInputData struct {
	Name            string `json:"copyString"`
	Type            string `json:"type"`
	Context         int    `json:"contextSize"`
	ReleaseDate     string `json:"releaseDate"`
	InputCost       string `json:"inputCost"`
	OutputCost      string `json:"outputCost"`
	CachedInputCost string `json:"cachedInputCost"`
	IsFree          bool   `json:"availableToFreeTier"`
}

type ModelOutputData struct {
	Name        string  `json:"name"`
	Context     int     `json:"context"`
	Release     string  `json:"release"`
	Input       float64 `json:"input"`
	Output      float64 `json:"output"`
	CachedInput float64 `json:"cachedInput"`
}

var err error

func toFloat(input string) float64 {
	val, err := strconv.ParseFloat(input, 64)
	if err != nil {
		return 0
	}

	return val
}

func main() {
	parseFlag := flag.String("parse", "", "Parse HTML data")
	flag.Parse()

	if *parseFlag != "" {
		var data []byte
		data, err = os.ReadFile(*parseFlag)
		if err != nil {
			log.Fatalf("failed to read file in %s: %v", *parseFlag, err)
		}

		content := string(data)
		scriptRe := regexp.MustCompile("(?s)<script>.*?</script>")

		scriptElems := scriptRe.FindAllString(content, -1)
		matchScript := ""

		for _, elem := range scriptElems {
			if !strings.HasPrefix(elem, "<script>self.__next_f.push") {
				continue
			}

			if !strings.Contains(elem, "openai") {
				continue
			}

			if strings.Contains(elem, "leaderboard") {
				continue
			}

			matchScript = elem
			break
		}

		if matchScript == "" {
			log.Fatal("unable to find model script in HTML")
		}

		// ========================================
		matchScript = strings.TrimPrefix(matchScript, "<script>self.__next_f.push(")
		matchScript = strings.TrimSuffix(matchScript, ")</script>")

		var parsedScriptArr []any
		err = json.Unmarshal([]byte(matchScript), &parsedScriptArr)
		if err != nil {
			log.Fatalf("failed to parse JSON level 1: %v", err)
		}

		if len(parsedScriptArr) < 2 {
			log.Fatalf("failed to parse JSON level 1: expected at least 2 elements, got %d", len(parsedScriptArr))
		}

		parsedScriptStr, ok := parsedScriptArr[1].(string)
		if !ok {
			log.Fatal("failed to parse JSON level 2")
		}

		_, parsedScriptStr, _ = strings.Cut(parsedScriptStr, ":")

		var parsedItemsArr []jsontext.Value
		err = json.Unmarshal([]byte(parsedScriptStr), &parsedItemsArr)
		if err != nil {
			log.Fatalf("failed to parse JSON level 3: %v", err)
		}

		// ========================================
		var models []ModelInputData
		for _, item := range parsedItemsArr {
			var data map[string]jsontext.Value

			err = json.Unmarshal(item, &data)
			if err != nil {
				continue
			}

			rawModels, _ := data["models"]
			err = json.Unmarshal(rawModels, &models)
			if err == nil {
				break
			}
		}

		if len(models) == 0 {
			log.Fatal("unable to find models")
		}

		// ========================================
		var freeModels []ModelInputData
		for _, model := range models {
			if !model.IsFree {
				continue
			}

			if model.Type != "chat" {
				continue
			}

			freeModels = append(freeModels, model)
		}

		// ========================================
		var output []ModelOutputData
		for _, model := range freeModels {
			output = append(output, ModelOutputData{
				Name:        model.Name,
				Context:     model.Context,
				Release:     model.ReleaseDate,
				Input:       toFloat(model.InputCost),
				Output:      toFloat(model.OutputCost),
				CachedInput: toFloat(model.CachedInputCost),
			})
		}

		encoded, err := json.Marshal(output, jsontext.WithIndent("  "))
		if err != nil {
			log.Fatalf("failed to marshal free models: %v", err)
		}

		fmt.Println(string(encoded))
	}
}
