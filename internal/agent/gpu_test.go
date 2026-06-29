package agent

import (
	"context"
	"errors"
	"testing"

	"exo-topology-demo/internal/model"
)

func TestParseNVIDIACSV(t *testing.T) {
	got, err := parseNVIDIA("NVIDIA A100-SXM4-80GB, 81920, 1024, 42, 61\nNVIDIA L4, 23034, [N/A], N/A, 37\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len=%d, want 2", len(got))
	}
	if got[0].Vendor != "NVIDIA" || got[0].Model != "NVIDIA A100-SXM4-80GB" || got[0].Index != 0 {
		t.Fatalf("unexpected identity: %#v", got[0])
	}
	if got[0].MemoryTotalBytes != 81920*1024*1024 || got[0].MemoryUsedBytes != 1024*1024*1024 {
		t.Fatalf("unexpected memory: %#v", got[0])
	}
	if got[0].UtilizationPercent == nil || *got[0].UtilizationPercent != 42 {
		t.Fatalf("unexpected utilization: %#v", got[0].UtilizationPercent)
	}
	if got[0].TemperatureCelsius == nil || *got[0].TemperatureCelsius != 61 {
		t.Fatalf("unexpected temperature: %#v", got[0].TemperatureCelsius)
	}
	if got[1].MemoryUsedBytes != 0 || got[1].UtilizationPercent != nil {
		t.Fatalf("missing values must stay unavailable: %#v", got[1])
	}
}

func TestParseROCmJSONToleratesVaryingKeys(t *testing.T) {
	input := `{
		"card0": {
			"Card series": "AMD Instinct MI210",
			"VRAM Total Memory (B)": "68702699520",
			"VRAM Total Used Memory (B)": "1073741824",
			"GPU use (%)": "73%",
			"Temperature (Sensor edge) (C)": "55.0"
		},
		"card1": {
			"Device Name": "Radeon PRO W6800",
			"vram_total": 34359738368,
			"GPU Utilization": "N/A"
		}
	}`
	got, err := parseROCm(input)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len=%d, want 2: %#v", len(got), got)
	}
	if got[0].Vendor != "AMD" || got[0].Model != "AMD Instinct MI210" || got[0].Index != 0 {
		t.Fatalf("unexpected first GPU: %#v", got[0])
	}
	if got[0].MemoryTotalBytes != 68702699520 || got[0].MemoryUsedBytes != 1073741824 {
		t.Fatalf("unexpected first memory: %#v", got[0])
	}
	if got[0].UtilizationPercent == nil || *got[0].UtilizationPercent != 73 {
		t.Fatalf("unexpected utilization: %#v", got[0])
	}
	if got[0].TemperatureCelsius == nil || *got[0].TemperatureCelsius != 55 {
		t.Fatalf("unexpected temperature: %#v", got[0])
	}
	if got[1].Model != "Radeon PRO W6800" || got[1].UtilizationPercent != nil {
		t.Fatalf("unexpected second GPU: %#v", got[1])
	}
}

func TestParseLSPCIFiltersDisplayGPUs(t *testing.T) {
	input := `00:02.0 VGA compatible controller: Intel Corporation UHD Graphics
01:00.0 3D controller: NVIDIA Corporation GA100 [A100 PCIe 40GB]
02:00.0 Display controller: Advanced Micro Devices, Inc. [AMD/ATI] Navi 21
03:00.0 Audio device: NVIDIA Corporation Device 1aef`
	got := parseLSPCI(input)
	if len(got) != 2 {
		t.Fatalf("got %#v", got)
	}
	wantVendors := []string{"NVIDIA", "AMD"}
	for i, want := range wantVendors {
		if got[i].Vendor != want || got[i].Index != i {
			t.Fatalf("gpu[%d]=%#v", i, got[i])
		}
	}
	if got[0].Model != "NVIDIA Corporation GA100 [A100 PCIe 40GB]" {
		t.Fatalf("unexpected model %q", got[0].Model)
	}
}

func TestMergeGPUsDoesNotDuplicateFallbackIdentity(t *testing.T) {
	primary := []model.GPU{{Vendor: "NVIDIA", Model: "A100", Index: 0}}
	fallback := []model.GPU{{Vendor: "NVIDIA", Model: "NVIDIA Corporation A100", Index: 0}}
	got := mergeGPUs(primary, fallback)
	if len(got) != 1 {
		t.Fatalf("got %#v", got)
	}
}

func TestCollectGPUsUsesLSPCIToCompletePartialVendorInventory(t *testing.T) {
	runner := func(_ context.Context, name string, _ ...string) ([]byte, error) {
		switch name {
		case "nvidia-smi":
			return []byte("NVIDIA A100, 40960, 1024, 42, 61\n"), nil
		case "rocm-smi":
			return nil, errors.New("not installed")
		case "lspci":
			return []byte("01:00.0 3D controller: NVIDIA Corporation A100\n" +
				"02:00.0 Display controller: Advanced Micro Devices, Inc. [AMD/ATI] Navi 21\n"), nil
		default:
			return nil, errors.New("unexpected command")
		}
	}

	got := collectGPUs(context.Background(), runner)
	if len(got) != 2 {
		t.Fatalf("got %#v", got)
	}
	if got[0].Vendor != "NVIDIA" || got[0].MemoryTotalBytes == 0 {
		t.Fatalf("lost primary NVIDIA metrics: %#v", got[0])
	}
	if got[1].Vendor != "AMD" {
		t.Fatalf("missing fallback AMD identity: %#v", got)
	}
}
