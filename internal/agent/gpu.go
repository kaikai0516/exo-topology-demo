package agent

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"exo-topology-demo/internal/model"
)

const commandTimeout = 2 * time.Second

var (
	numericPrefix = regexp.MustCompile(`[-+]?(?:\d+(?:\.\d*)?|\.\d+)`)
	amdVendor     = regexp.MustCompile(`\b(?:amd|ati)\b|advanced micro devices`)
)

type commandRunner func(context.Context, string, ...string) ([]byte, error)

func runCommand(ctx context.Context, name string, args ...string) ([]byte, error) {
	commandCtx, cancel := context.WithTimeout(ctx, commandTimeout)
	defer cancel()
	return exec.CommandContext(commandCtx, name, args...).Output()
}

func parseNVIDIA(contents string) ([]model.GPU, error) {
	reader := csv.NewReader(strings.NewReader(contents))
	reader.TrimLeadingSpace = true
	reader.FieldsPerRecord = -1
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}
	var result []model.GPU
	for _, record := range records {
		if len(record) == 1 && strings.TrimSpace(record[0]) == "" {
			continue
		}
		if len(record) < 5 {
			return nil, fmt.Errorf("nvidia-smi row has %d fields, want 5", len(record))
		}
		gpu := model.GPU{
			Vendor: "NVIDIA",
			Model:  strings.TrimSpace(record[0]),
			Index:  len(result),
		}
		gpu.MemoryTotalBytes = mibToBytes(record[1])
		gpu.MemoryUsedBytes = mibToBytes(record[2])
		gpu.UtilizationPercent = optionalFloat(record[3])
		gpu.TemperatureCelsius = optionalFloat(record[4])
		result = append(result, gpu)
	}
	return result, nil
}

func parseROCm(contents string) ([]model.GPU, error) {
	var root any
	decoder := json.NewDecoder(strings.NewReader(contents))
	decoder.UseNumber()
	if err := decoder.Decode(&root); err != nil {
		return nil, err
	}
	cards, ok := root.(map[string]any)
	if !ok {
		return nil, errors.New("rocm-smi response is not an object")
	}
	keys := make([]string, 0, len(cards))
	for key, value := range cards {
		if _, ok := value.(map[string]any); ok {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	result := make([]model.GPU, 0, len(keys))
	for _, card := range keys {
		values := cards[card].(map[string]any)
		gpu := model.GPU{Vendor: "AMD", Index: len(result)}
		for key, raw := range values {
			normalized := normalizeKey(key)
			switch {
			case gpu.Model == "" && (strings.Contains(normalized, "cardseries") ||
				strings.Contains(normalized, "devicename") ||
				strings.Contains(normalized, "productname")):
				gpu.Model = strings.TrimSpace(fmt.Sprint(raw))
			case strings.Contains(normalized, "vram") && strings.Contains(normalized, "total") &&
				!strings.Contains(normalized, "used"):
				gpu.MemoryTotalBytes = optionalUint(raw)
			case strings.Contains(normalized, "vram") && strings.Contains(normalized, "used"):
				gpu.MemoryUsedBytes = optionalUint(raw)
			case (strings.Contains(normalized, "gpuuse") || strings.Contains(normalized, "gpuutil")) &&
				!strings.Contains(normalized, "memory"):
				gpu.UtilizationPercent = optionalFloatAny(raw)
			case strings.Contains(normalized, "temperature") || strings.Contains(normalized, "temp"):
				gpu.TemperatureCelsius = optionalFloatAny(raw)
			}
		}
		if gpu.Model == "" {
			gpu.Model = card
		}
		result = append(result, gpu)
	}
	return result, nil
}

func parseLSPCI(contents string) []model.GPU {
	var result []model.GPU
	for _, line := range strings.Split(contents, "\n") {
		lower := strings.ToLower(line)
		if !strings.Contains(lower, "vga compatible controller") &&
			!strings.Contains(lower, "3d controller") &&
			!strings.Contains(lower, "display controller") {
			continue
		}
		modelName := strings.TrimSpace(line)
		if _, description, ok := strings.Cut(modelName, ": "); ok {
			modelName = description
			if _, description, ok = strings.Cut(description, ": "); ok {
				modelName = description
			}
		}
		lowerModelName := strings.ToLower(modelName)
		vendor := ""
		switch {
		case strings.Contains(lowerModelName, "nvidia"):
			vendor = "NVIDIA"
		case amdVendor.MatchString(lowerModelName):
			vendor = "AMD"
		default:
			continue
		}
		result = append(result, model.GPU{
			Vendor: vendor,
			Model:  modelName,
			Index:  len(result),
		})
	}
	return result
}

func collectGPUs(ctx context.Context, runner commandRunner) []model.GPU {
	var result []model.GPU
	if output, err := runner(ctx, "nvidia-smi",
		"--query-gpu=name,memory.total,memory.used,utilization.gpu,temperature.gpu",
		"--format=csv,noheader,nounits"); err == nil {
		if gpus, parseErr := parseNVIDIA(string(output)); parseErr == nil {
			result = append(result, gpus...)
		}
	}
	if output, err := runner(ctx, "rocm-smi",
		"--showproductname", "--showmeminfo", "vram", "--showuse", "--showtemp", "--json"); err == nil {
		if gpus, parseErr := parseROCm(string(output)); parseErr == nil {
			result = append(result, gpus...)
		}
	}
	if output, err := runner(ctx, "lspci"); err == nil {
		result = mergeGPUs(result, parseLSPCI(string(output)))
	}
	for index := range result {
		result[index].Index = index
	}
	return result
}

func mergeGPUs(primary, fallback []model.GPU) []model.GPU {
	result := append([]model.GPU(nil), primary...)
	primaryVendors := make(map[string]struct{}, len(primary))
	for _, gpu := range primary {
		primaryVendors[gpu.Vendor] = struct{}{}
	}
	for _, gpu := range fallback {
		if _, exists := primaryVendors[gpu.Vendor]; !exists {
			result = append(result, gpu)
		}
	}
	return result
}

func normalizeKey(key string) string {
	var result strings.Builder
	for _, r := range strings.ToLower(key) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			result.WriteRune(r)
		}
	}
	return result.String()
}

func optionalFloat(value string) *float64 {
	return optionalFloatAny(value)
}

func optionalFloatAny(value any) *float64 {
	match := numericPrefix.FindString(fmt.Sprint(value))
	if match == "" {
		return nil
	}
	parsed, err := strconv.ParseFloat(match, 64)
	if err != nil {
		return nil
	}
	return &parsed
}

func optionalUint(value any) uint64 {
	parsed := optionalFloatAny(value)
	if parsed == nil || *parsed < 0 {
		return 0
	}
	return uint64(*parsed)
}

func mibToBytes(value string) uint64 {
	return optionalUint(value) * 1024 * 1024
}
