package main

import (
	"embed"
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"math"
	"math/rand"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed web
var webFS embed.FS

//go:embed datasets/ai4i2020.csv
var ai4iCSV []byte

var (
	mu           sync.Mutex
	state        *State
	dataFile     string
	activeModel  Predictor
	uploadedData = map[string][][]string{}
	uploadedInfo = map[string]DatasetInfo{}
	rng          = rand.New(rand.NewSource(time.Now().UnixNano()))
	idCounter    = 1000
)

func nextID(prefix string) string {
	idCounter++
	return fmt.Sprintf("%s-%d", prefix, idCounter)
}

var machineTypes = []string{"Motor", "Pump", "Compressor", "Conveyor", "Robotic Arm", "CNC Machine", "Fan", "Turbine", "Generator", "Gearbox", "Boiler", "Press", "Mixer", "Packaging Machine"}

func defaultMachine(id, typ, zone string, x, y float64) *Machine {
	baseRPM := map[string]float64{"Motor": 1480, "Pump": 2900, "Compressor": 1750, "Conveyor": 120, "Robotic Arm": 60, "CNC Machine": 6000, "Fan": 960, "Turbine": 3000, "Generator": 1500, "Gearbox": 750, "Boiler": 0, "Press": 45, "Mixer": 220, "Packaging Machine": 90}[typ]
	return &Machine{
		ID: id, Name: typ + " " + id, Type: typ, Zone: zone, X: x, Y: y,
		Status: "running", Load: 0.55 + rng.Float64()*0.25, Health: 88 + rng.Float64()*10,
		Temp: 52 + rng.Float64()*14, Vibration: 1.6 + rng.Float64()*1.4, Pressure: 4.5 + rng.Float64()*2,
		RPM: baseRPM, Torque: 28 + rng.Float64()*22, ToolWear: rng.Float64() * 90,
		Current: 18 + rng.Float64()*20, Voltage: 415, Humidity: 42 + rng.Float64()*10,
		Flow: 30 + rng.Float64()*40, Hours: 1200 + rng.Float64()*6000, Degradation: rng.Float64() * 0.15,
	}
}

func seedState() *State {
	s := &State{Alerts: []*Alert{}, Diagrams: []*Diagram{}, Models: []ModelResult{}, FactoryName: "INDUSTRIX Demo Plant — Bengaluru", Sim: SimSettings{Running: true, Speed: 1, Noise: 1, Mode: "simulated"}}
	layout := []struct {
		id, typ, zone string
		x, y          float64
	}{
		{"MTR-001", "Motor", "Production A", 2, 2}, {"PMP-001", "Pump", "Utilities", 2, 6},
		{"CMP-001", "Compressor", "Utilities", 5, 6}, {"CNV-001", "Conveyor", "Production A", 5, 2},
		{"ROB-001", "Robotic Arm", "Assembly", 8, 2}, {"CNC-001", "CNC Machine", "Machining", 8, 6},
		{"FAN-001", "Fan", "Utilities", 11, 6}, {"TRB-001", "Turbine", "Power", 11, 2},
		{"GEN-001", "Generator", "Power", 14, 2}, {"GBX-001", "Gearbox", "Production A", 14, 6},
		{"CNV-002", "Conveyor", "Assembly", 17, 2}, {"PKG-001", "Packaging Machine", "Packaging", 17, 6},
	}
	for _, l := range layout {
		s.Machines = append(s.Machines, defaultMachine(l.id, l.typ, l.zone, l.x, l.y))
	}
	s.Tasks = []*Task{{ID: "WO-1", MachineID: "CMP-001", Title: "Inspect compressor air filter", Priority: "Medium", Status: "open", CreatedAt: time.Now()}}
	return s
}

func saveLocked() {
	if dataFile == "" {
		return
	}
	// Trim history before persisting
	cp := *state
	b, err := json.MarshalIndent(cp, "", "  ")
	if err == nil {
		_ = os.WriteFile(dataFile, b, 0644)
	}
}

func loadState() {
	exe, _ := os.Executable()
	dir := filepath.Dir(exe)
	if strings.Contains(dir, "go-build") || strings.Contains(dir, os.TempDir()) {
		dir, _ = os.Getwd()
	}
	dataFile = filepath.Join(dir, "industrix-data.json")
	if b, err := os.ReadFile(dataFile); err == nil {
		var s State
		if json.Unmarshal(b, &s) == nil && len(s.Machines) > 0 {
			state = &s
			return
		}
	}
	state = seedState()
}

// ---------- Simulation engine ----------
func simulateTick() {
	mu.Lock()
	defer mu.Unlock()
	if !state.Sim.Running {
		return
	}
	state.Sim.Tick++
	for _, m := range state.Machines {
		if m.Status == "offline" || m.Status == "maintenance" {
			m.RPM *= 0.8
			m.PowerKW = 0
			m.Temp = math.Max(30, m.Temp-0.4)
			continue
		}
		noise := func(scale float64) float64 { return (rng.Float64() - 0.5) * scale * state.Sim.Noise }
		// fault progression
		switch m.Fault {
		case "bearing_wear", "vibration":
			m.Degradation = math.Min(1, m.Degradation+0.004*state.Sim.Speed)
			m.Vibration += 0.06 * state.Sim.Speed
		case "overheating", "cooling_failure":
			m.Temp += 0.55 * state.Sim.Speed
			m.Degradation = math.Min(1, m.Degradation+0.003*state.Sim.Speed)
		case "pressure_loss", "cavitation":
			m.Pressure = math.Max(0.4, m.Pressure-0.08*state.Sim.Speed)
			m.Flow = math.Max(2, m.Flow-0.7*state.Sim.Speed)
			m.Vibration += 0.03 * state.Sim.Speed
		case "overload":
			m.Load = math.Min(1.25, m.Load+0.01*state.Sim.Speed)
			m.Temp += 0.3 * state.Sim.Speed
		case "jam":
			m.RPM *= 0.92
			m.Current += 0.8
			m.Temp += 0.25 * state.Sim.Speed
		case "degradation":
			m.Degradation = math.Min(1, m.Degradation+0.0025*state.Sim.Speed)
			m.Vibration += 0.02 * state.Sim.Speed
			m.Temp += 0.08 * state.Sim.Speed
		case "sensor_failure":
			m.Temp += noise(18)
		case "sudden_failure":
			m.Status = "critical"
			m.RPM *= 0.6
			m.Degradation = 1
		default:
			// recovery toward nominal when no fault
			m.Vibration += (2.2 - m.Vibration) * 0.03
			m.Temp += (58 - m.Temp) * 0.02
			m.Pressure += (5.5 - m.Pressure) * 0.03
			m.Degradation = math.Max(0, m.Degradation-0.0006)
		}
		m.Temp += noise(0.7) + (m.Load-0.65)*0.35
		m.Vibration = math.Max(0.2, m.Vibration+noise(0.18)+m.Degradation*0.02)
		m.Pressure = math.Max(0.2, m.Pressure+noise(0.12))
		m.Current = math.Max(1, 42*m.Load*(0.7+m.Degradation*0.5)+noise(1.2))
		m.PowerKW = m.Voltage * m.Current * 1.732 * 0.86 / 1000
		m.Torque = math.Max(2, 55*m.Load+noise(2))
		m.ToolWear = math.Min(260, m.ToolWear+0.02*state.Sim.Speed)
		m.Hours += 0.001 * state.Sim.Speed

		// Health / anomaly / failure probability are separate values.
		health := 100 - m.Degradation*55 - math.Max(0, m.Temp-70)*0.9 - math.Max(0, m.Vibration-4)*4.5 - math.Max(0, m.Load-0.95)*35
		m.Health = math.Max(2, math.Min(100, health))
		m.Anomaly = math.Max(0, math.Min(1, (math.Abs(m.Temp-58)/45+math.Abs(m.Vibration-2.2)/7+math.Abs(m.Pressure-5.5)/6)/3+m.Degradation*0.35))
		if activeModel != nil {
			// Map live sensors onto AI4I feature space (documented approximation).
			clamp := func(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }
			airK := clamp(297+(m.Temp-55)*0.22, 295, 306)
			feat := []float64{airK, clamp(airK+9.5+(m.Temp-55)*0.08, 305, 315), clamp(m.RPM, 1200, 2850), clamp(m.Torque, 5, 76), clamp(m.ToolWear, 0, 253)}
			z := -4.2 + m.Degradation*5.5 + math.Max(0, m.Temp-72)*0.16 + math.Max(0, m.Vibration-4.5)*0.7 + math.Max(0, m.Load-1)*2.5
			heuristic := 1 / (1 + math.Exp(-z))
			// Blend trained-model probability with the live degradation heuristic,
			// since AI4I features alone don't capture vibration/degradation.
			m.FailureProb = 0.55*activeModel.PredictProba(feat) + 0.45*heuristic
		} else {
			z := -4.2 + m.Degradation*5.5 + math.Max(0, m.Temp-72)*0.16 + math.Max(0, m.Vibration-4.5)*0.7 + math.Max(0, m.Load-1)*2.5
			m.FailureProb = 1 / (1 + math.Exp(-z))
		}
		// RUL only as a degradation-based estimate, labelled as such in UI.
		if m.Degradation > 0.03 {
			m.RULHours = math.Max(1, (1-m.Degradation)*2400*(m.Health/100))
		} else {
			m.RULHours = 0
		}
		switch {
		case m.Health < 38 || m.FailureProb > 0.72:
			m.Status = "critical"
		case m.Health < 58 || m.FailureProb > 0.45:
			m.Status = "degraded"
		case m.Health < 75 || m.Anomaly > 0.45:
			m.Status = "warning"
		default:
			m.Status = "running"
		}
		m.History = append(m.History, Point{T: time.Now().Unix(), Temp: m.Temp, Vibration: m.Vibration, Health: m.Health, Failure: m.FailureProb, Power: m.PowerKW})
		if len(m.History) > 120 {
			m.History = m.History[len(m.History)-120:]
		}
		maybeAlert(m)
	}
	if state.Sim.Tick%10 == 0 {
		saveLocked()
	}
}

func maybeAlert(m *Machine) {
	sev, title := "", ""
	switch {
	case m.Status == "critical":
		sev, title = "Critical", "Critical failure risk"
	case m.Temp > 88:
		sev, title = "High", "Overheating detected"
	case m.Vibration > 7:
		sev, title = "High", "Excessive vibration"
	case m.Status == "degraded":
		sev, title = "Medium", "Machine degraded"
	case m.Anomaly > 0.55:
		sev, title = "Medium", "Sensor anomaly"
	default:
		return
	}
	for _, a := range state.Alerts {
		if a.MachineID == m.ID && a.Title == title && a.Status == "active" {
			return // dedupe
		}
	}
	state.Alerts = append([]*Alert{{
		ID: nextID("AL"), MachineID: m.ID, Severity: sev, Title: title, Status: "active", CreatedAt: time.Now(),
		Detail: fmt.Sprintf("%s (%s): temp %.1f°C, vibration %.2f mm/s, health %.0f%%, failure probability %.0f%%. Simulated sensor data.", m.Name, m.ID, m.Temp, m.Vibration, m.Health, m.FailureProb*100),
	}}, state.Alerts...)
	if len(state.Alerts) > 100 {
		state.Alerts = state.Alerts[:100]
	}
}

// ---------- Helpers ----------
func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
func readJSON(r *http.Request, v interface{}) { json.NewDecoder(r.Body).Decode(v) }

func findMachine(id string) *Machine {
	for _, m := range state.Machines {
		if m.ID == id {
			return m
		}
	}
	return nil
}

// ---------- API ----------
func apiState(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	total, running, critical, energy, healthSum, predicted := len(state.Machines), 0, 0, 0.0, 0.0, 0
	for _, m := range state.Machines {
		if m.Status == "running" || m.Status == "warning" {
			running++
		}
		if m.Status == "critical" {
			critical++
		}
		if m.FailureProb > 0.45 {
			predicted++
		}
		energy += m.PowerKW
		healthSum += m.Health
	}
	active := 0
	for _, a := range state.Alerts {
		if a.Status == "active" {
			active++
		}
	}
	writeJSON(w, map[string]interface{}{
		"state": state,
		"kpis": map[string]interface{}{
			"total": total, "running": running, "critical": critical, "activeAlerts": active,
			"avgHealth": healthSum / math.Max(1, float64(total)), "energyKW": energy, "predictedFailures": predicted,
		},
	})
}

func apiSim(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Action    string  `json:"action"`
		MachineID string  `json:"machineId"`
		Fault     string  `json:"fault"`
		Speed     float64 `json:"speed"`
		Load      float64 `json:"load"`
	}
	readJSON(r, &req)
	mu.Lock()
	defer mu.Unlock()
	switch req.Action {
	case "pause":
		state.Sim.Running = false
	case "resume":
		state.Sim.Running = true
	case "speed":
		if req.Speed > 0 {
			state.Sim.Speed = req.Speed
		}
	case "reset":
		factory := state.FactoryName
		state = seedState()
		state.FactoryName = factory
		activeModel = nil
	case "fault":
		if m := findMachine(req.MachineID); m != nil {
			m.Fault = req.Fault
			if req.Fault == "" || req.Fault == "none" {
				m.Fault = ""
				if m.Status == "critical" {
					m.Status = "running"
				}
			}
			if req.Fault == "offline" {
				m.Status = "offline"
				m.Fault = ""
			}
			if req.Fault == "maintenance" {
				m.Status = "maintenance"
				m.Fault = ""
			}
			if req.Fault == "restart" {
				m.Status = "running"
				m.Fault = ""
				m.Degradation = math.Max(0, m.Degradation-0.25)
				m.Vibration = 2.2
				m.Temp = 58
			}
		}
	case "load":
		if m := findMachine(req.MachineID); m != nil && req.Load > 0 {
			m.Load = req.Load
		}
	case "estop":
		for _, m := range state.Machines {
			m.Status = "offline"
			m.Fault = ""
		}
	case "startall":
		for _, m := range state.Machines {
			m.Status = "running"
			m.Fault = ""
		}
	}
	saveLocked()
	writeJSON(w, map[string]bool{"ok": true})
}

func apiMachines(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Action string   `json:"action"`
		M      *Machine `json:"machine"`
		ID     string   `json:"id"`
	}
	readJSON(r, &req)
	mu.Lock()
	defer mu.Unlock()
	switch req.Action {
	case "add":
		typ := req.M.Type
		if typ == "" {
			typ = "Motor"
		}
		id := req.M.ID
		if id == "" || findMachine(id) != nil {
			id = nextID(strings.ToUpper(typ[:min(3, len(typ))]))
		}
		m := defaultMachine(id, typ, req.M.Zone, req.M.X, req.M.Y)
		if req.M.Name != "" {
			m.Name = req.M.Name
		}
		if m.Zone == "" {
			m.Zone = "Production A"
		}
		if m.X == 0 && m.Y == 0 {
			m.X, m.Y = 2+float64(len(state.Machines)%6)*3, 10
		}
		state.Machines = append(state.Machines, m)
	case "delete":
		out := state.Machines[:0]
		for _, m := range state.Machines {
			if m.ID != req.ID {
				out = append(out, m)
			}
		}
		state.Machines = out
	case "duplicate":
		if m := findMachine(req.ID); m != nil {
			cp := *m
			cp.ID = nextID(strings.ToUpper(m.Type[:min(3, len(m.Type))]))
			cp.Name = m.Name + " copy"
			cp.X += 1.5
			cp.History = nil
			state.Machines = append(state.Machines, &cp)
		}
	case "move":
		if m := findMachine(req.ID); m != nil && req.M != nil {
			m.X, m.Y, m.Rotation = req.M.X, req.M.Y, req.M.Rotation
		}
	}
	saveLocked()
	writeJSON(w, map[string]bool{"ok": true})
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// Layout generator: parses counts from natural language, falls back to templates.
func apiLayout(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Prompt   string `json:"prompt"`
		Template string `json:"template"`
	}
	readJSON(r, &req)
	templates := map[string]map[string]int{
		"automotive":   {"Conveyor": 4, "Robotic Arm": 4, "Motor": 3, "Compressor": 2, "CNC Machine": 2, "Packaging Machine": 1},
		"electronics":  {"Conveyor": 3, "Robotic Arm": 3, "CNC Machine": 3, "Fan": 2, "Packaging Machine": 2, "Motor": 2},
		"food":         {"Mixer": 3, "Conveyor": 4, "Pump": 3, "Boiler": 1, "Packaging Machine": 3, "Fan": 2},
		"chemical":     {"Pump": 4, "Mixer": 3, "Boiler": 2, "Compressor": 2, "Fan": 2, "Motor": 3},
		"textile":      {"Motor": 6, "Conveyor": 3, "Fan": 3, "Compressor": 2, "Packaging Machine": 1},
		"steel":        {"Furnace": 0, "Press": 3, "Conveyor": 4, "Motor": 4, "Turbine": 1, "Generator": 1, "Fan": 3},
		"pharma":       {"Mixer": 3, "Pump": 3, "Packaging Machine": 3, "Fan": 3, "Conveyor": 2},
		"water":        {"Pump": 6, "Fan": 2, "Motor": 4, "Compressor": 2, "Generator": 1},
		"general":      {"Motor": 3, "Pump": 2, "Conveyor": 3, "Robotic Arm": 2, "CNC Machine": 2, "Compressor": 1, "Fan": 1, "Packaging Machine": 1},
	}
	counts := map[string]int{}
	if t, ok := templates[strings.ToLower(req.Template)]; ok {
		for k, v := range t {
			if v > 0 {
				counts[k] = v
			}
		}
	}
	if req.Prompt != "" {
		words := map[string]int{"one": 1, "two": 2, "three": 3, "four": 4, "five": 5, "six": 6, "seven": 7, "eight": 8, "nine": 9, "ten": 10, "a": 1, "an": 1}
		aliases := map[string]string{"motor": "Motor", "pump": "Pump", "compressor": "Compressor", "conveyor": "Conveyor", "robotic arm": "Robotic Arm", "robot": "Robotic Arm", "cnc": "CNC Machine", "fan": "Fan", "turbine": "Turbine", "generator": "Generator", "gearbox": "Gearbox", "boiler": "Boiler", "press": "Press", "mixer": "Mixer", "packaging": "Packaging Machine"}
		text := strings.ToLower(req.Prompt)
		for alias, typ := range aliases {
			re := regexp.MustCompile(`(\d+|one|two|three|four|five|six|seven|eight|nine|ten)\s+(?:\w+\s+){0,2}?` + regexp.QuoteMeta(alias))
			if m := re.FindStringSubmatch(text); m != nil {
				n, err := strconv.Atoi(m[1])
				if err != nil {
					n = words[m[1]]
				}
				counts[typ] = n
			} else if regexp.MustCompile(`\b`+regexp.QuoteMeta(alias)+`s?\b`).MatchString(text) && counts[typ] == 0 {
				counts[typ] = 1
			}
		}
	}
	if len(counts) == 0 {
		counts = templates["general"]
	}
	mu.Lock()
	defer mu.Unlock()
	state.Machines = nil
	state.Alerts = []*Alert{}
	prefix := map[string]string{"Motor": "MTR", "Pump": "PMP", "Compressor": "CMP", "Conveyor": "CNV", "Robotic Arm": "ROB", "CNC Machine": "CNC", "Fan": "FAN", "Turbine": "TRB", "Generator": "GEN", "Gearbox": "GBX", "Boiler": "BLR", "Press": "PRS", "Mixer": "MIX", "Packaging Machine": "PKG"}
	zones := []string{"Production A", "Assembly", "Utilities", "Machining", "Packaging", "Power"}
	i := 0
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, typ := range keys {
		for n := 1; n <= counts[typ]; n++ {
			x := 2 + float64(i%6)*3.2
			y := 2 + float64(i/6)*4
			state.Machines = append(state.Machines, defaultMachine(fmt.Sprintf("%s-%03d", prefix[typ], n), typ, zones[i%len(zones)], x, y))
			i++
		}
	}
	saveLocked()
	writeJSON(w, map[string]interface{}{"ok": true, "machines": len(state.Machines), "counts": counts})
}

// ---------- Datasets & ML ----------
func parseCSV(data []byte) ([][]string, error) {
	r := csv.NewReader(strings.NewReader(strings.TrimPrefix(string(data), "\ufeff")))
	r.FieldsPerRecord = -1
	return r.ReadAll()
}

func datasetInfo(id, name, source, license, url, available string, rows [][]string) DatasetInfo {
	info := DatasetInfo{ID: id, Name: name, Source: source, License: license, DownloadURL: url, Available: available, Missing: map[string]int{}, Means: map[string]float64{}}
	if len(rows) == 0 {
		return info
	}
	info.Columns = rows[0]
	info.Rows = len(rows) - 1
	seen := map[string]bool{}
	sums, counts := map[string]float64{}, map[string]int{}
	labelIdx := -1
	for j, c := range info.Columns {
		lc := strings.ToLower(c)
		if strings.Contains(lc, "failure") || lc == "label" || lc == "target" || lc == "response" {
			labelIdx = j
		}
	}
	labelCounts := map[string]int{}
	for _, row := range rows[1:] {
		key := strings.Join(row, "|")
		if seen[key] {
			info.Duplicates++
		}
		seen[key] = true
		for j, c := range info.Columns {
			if j >= len(row) || strings.TrimSpace(row[j]) == "" {
				info.Missing[c]++
				continue
			}
			if v, err := strconv.ParseFloat(row[j], 64); err == nil {
				sums[c] += v
				counts[c]++
			}
		}
		if labelIdx >= 0 && labelIdx < len(row) {
			labelCounts[row[labelIdx]]++
		}
	}
	for c := range sums {
		info.Means[c] = sums[c] / float64(counts[c])
	}
	if len(labelCounts) > 0 {
		info.LabelCounts = labelCounts
	}
	for i := 1; i < len(rows) && i <= 6; i++ {
		info.Preview = append(info.Preview, rows[i])
	}
	return info
}

func apiDatasets(w http.ResponseWriter, r *http.Request) {
	rows, _ := parseCSV(ai4iCSV)
	catalog := []DatasetInfo{
		datasetInfo("ai4i", "AI4I 2020 Predictive Maintenance", "UCI Machine Learning Repository", "CC BY 4.0", "https://archive.ics.uci.edu/dataset/601/ai4i+2020+predictive+maintenance+dataset", "Bundled in this app — ready to train", rows),
		{ID: "cmapss", Name: "NASA C-MAPSS Turbofan Degradation (FD001–FD004)", Source: "NASA Prognostics Data Repository", License: "Public (NASA)", DownloadURL: "https://phm-datasets.s3.amazonaws.com/NASA/6.+Turbofan+Engine+Degradation+Simulation+Data+Set.zip", Available: "Download from NASA, then upload the CSV here for RUL modelling"},
		{ID: "bosch", Name: "Bosch Production Line Performance", Source: "Kaggle", License: "Kaggle competition rules", DownloadURL: "https://www.kaggle.com/c/bosch-production-line-performance/data", Available: "Requires Kaggle login — download manually, then upload CSV here"},
	}
	mu.Lock()
	for _, info := range uploadedInfo {
		catalog = append(catalog, info)
	}
	mu.Unlock()
	writeJSON(w, catalog)
}

func apiUploadDataset(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "file required", 400)
		return
	}
	defer file.Close()
	data, _ := io.ReadAll(file)
	rows, err := parseCSV(data)
	if err != nil || len(rows) < 2 {
		http.Error(w, "Could not parse CSV. Upload a CSV with a header row.", 400)
		return
	}
	id := "upload-" + strconv.FormatInt(time.Now().Unix(), 10)
	info := datasetInfo(id, header.Filename, "User upload", "User supplied", "", "Uploaded — ready to train if it has numeric features + a failure/label column", rows)
	mu.Lock()
	uploadedData[id] = rows
	uploadedInfo[id] = info
	mu.Unlock()
	writeJSON(w, info)
}

func extractXY(rows [][]string) ([][]float64, []int, []string, error) {
	if len(rows) < 10 {
		return nil, nil, nil, fmt.Errorf("not enough rows")
	}
	header := rows[0]
	labelIdx := -1
	for j, c := range header {
		lc := strings.ToLower(strings.TrimSpace(c))
		if lc == "machine failure" || lc == "label" || lc == "target" || lc == "failure" || lc == "response" {
			labelIdx = j
		}
	}
	if labelIdx < 0 {
		return nil, nil, nil, fmt.Errorf("no label column found (expected 'Machine failure', 'label', 'target' or 'failure')")
	}
	// numeric feature columns (skip IDs / categorical), cap at 12
	var featIdx []int
	var names []string
	for j, c := range header {
		if j == labelIdx {
			continue
		}
		lc := strings.ToLower(c)
		if strings.Contains(lc, "id") || lc == "type" || lc == "udi" {
			continue
		}
		numeric := 0
		for i := 1; i < len(rows) && i < 200; i++ {
			if j < len(rows[i]) {
				if _, err := strconv.ParseFloat(rows[i][j], 64); err == nil {
					numeric++
				}
			}
		}
		if numeric > 50 && len(featIdx) < 12 {
			featIdx = append(featIdx, j)
			names = append(names, c)
		}
	}
	var X [][]float64
	var y []int
	for _, row := range rows[1:] {
		if labelIdx >= len(row) {
			continue
		}
		lv, err := strconv.ParseFloat(row[labelIdx], 64)
		if err != nil {
			continue
		}
		feat := make([]float64, len(featIdx))
		ok := true
		for k, j := range featIdx {
			v, err := strconv.ParseFloat(row[j], 64)
			if err != nil {
				ok = false
				break
			}
			feat[k] = v
		}
		if ok {
			X = append(X, feat)
			if lv > 0.5 {
				y = append(y, 1)
			} else {
				y = append(y, 0)
			}
		}
	}
	return X, y, names, nil
}

func apiTrain(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Model   string `json:"model"`
		Dataset string `json:"dataset"`
	}
	readJSON(r, &req)
	var rows [][]string
	datasetName := "AI4I 2020 (UCI)"
	if req.Dataset == "" || req.Dataset == "ai4i" {
		rows, _ = parseCSV(ai4iCSV)
	} else {
		mu.Lock()
		rows = uploadedData[req.Dataset]
		if info, ok := uploadedInfo[req.Dataset]; ok {
			datasetName = info.Name
		}
		mu.Unlock()
	}
	if rows == nil {
		http.Error(w, "dataset not found — upload it first", 400)
		return
	}
	X, y, names, err := extractXY(rows)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	// For the bundled AI4I set, train on the 5 core sensor features so live
	// machine prediction maps cleanly. Failure-mode columns (TWF/HDF/...) are
	// excluded to avoid label leakage.
	if req.Dataset == "" || req.Dataset == "ai4i" {
		keep := []string{"Air temperature [K]", "Process temperature [K]", "Rotational speed [rpm]", "Torque [Nm]", "Tool wear [min]"}
		var idx []int
		for _, k := range keep {
			for i, n := range names {
				if n == k {
					idx = append(idx, i)
				}
			}
		}
		if len(idx) == 5 {
			names = keep
			for i := range X {
				row := make([]float64, 5)
				for k, j := range idx {
					row[k] = X[i][j]
				}
				X[i] = row
			}
		}
	}
	result, pred := trainModel(req.Model, X, y, names, datasetName)
	mu.Lock()
	state.Models = append([]ModelResult{result}, state.Models...)
	if len(state.Models) > 12 {
		state.Models = state.Models[:12]
	}
	if datasetName == "AI4I 2020 (UCI)" {
		activeModel = pred // live machines now scored by the trained model
	}
	saveLocked()
	mu.Unlock()
	writeJSON(w, result)
}

// ---------- Diagram Studio ----------
func apiDiagram(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Prompt string `json:"prompt"`
		Type   string `json:"type"`
	}
	readJSON(r, &req)
	title := req.Prompt
	if title == "" {
		title = "INDUSTRIX AI System Architecture"
	}
	var mermaid string
	switch req.Type {
	case "er":
		mermaid = "erDiagram\n  FACTORY ||--o{ MACHINE : contains\n  MACHINE ||--o{ SENSOR : has\n  SENSOR ||--o{ SENSOR_READING : produces\n  MACHINE ||--o{ ALERT : raises\n  MACHINE ||--o{ MAINTENANCE_TASK : needs\n  DATASET ||--o{ ML_MODEL : trains\n  ML_MODEL ||--o{ PREDICTION : makes\n  PREDICTION }o--|| MACHINE : scores"
	case "sequence":
		mermaid = "sequenceDiagram\n  participant S as Sensor\n  participant E as Edge Gateway\n  participant B as Backend API\n  participant M as ML Model\n  participant U as Operator\n  S->>E: temperature, vibration, RPM\n  E->>B: MQTT / REST telemetry\n  B->>M: feature vector\n  M-->>B: failure probability\n  B-->>U: alert + recommendation"
	case "ml":
		mermaid = "flowchart LR\n  A[Dataset: AI4I / C-MAPSS / Upload] --> B[Cleaning & Validation]\n  B --> C[Feature Engineering]\n  C --> D[Train/Test Split]\n  D --> E[Logistic Regression]\n  D --> F[Random Forest]\n  D --> G[Gradient Boosting]\n  E --> H[Evaluation: F1, ROC-AUC]\n  F --> H\n  G --> H\n  H --> I[Deployed Model]\n  I --> J[Live Machine Scoring]"
	case "iot":
		mermaid = "flowchart LR\n  subgraph Factory Floor\n    S1[Temp Sensor] --> PLC[PLC Cabinet]\n    S2[Vibration Sensor] --> PLC\n    S3[Pressure Sensor] --> PLC\n  end\n  PLC --> GW[IoT Edge Gateway]\n  GW -->|MQTT| BROKER[MQTT Broker]\n  BROKER --> API[INDUSTRIX Backend]\n  API --> DB[(Database)]\n  API --> ML[ML Inference]\n  API --> UI[Digital Twin UI]"
	case "state":
		mermaid = "stateDiagram-v2\n  [*] --> Running\n  Running --> Warning: anomaly score high\n  Warning --> Degraded: health < 58%\n  Degraded --> Critical: failure prob > 72%\n  Critical --> Maintenance: work order created\n  Maintenance --> Running: repair verified\n  Running --> Offline: emergency stop\n  Offline --> Running: restart"
	default:
		mermaid = "flowchart TB\n  subgraph Frontend\n    UI[Digital Twin + Dashboard]\n    DS[Diagram Studio]\n  end\n  subgraph Backend\n    API[REST API + Simulation Engine]\n    ML[ML Center]\n    AL[Alert Engine]\n  end\n  subgraph Data\n    DB[(Machine / Alert / Task Store)]\n    DATA[AI4I Dataset + Uploads]\n  end\n  UI --> API\n  DS --> API\n  API --> DB\n  API --> ML\n  DATA --> ML\n  ML --> AL\n  AL --> UI"
	}
	d := &Diagram{ID: nextID("DG"), Title: title, Type: req.Type, Mermaid: mermaid, CreatedAt: time.Now()}
	mu.Lock()
	state.Diagrams = append([]*Diagram{d}, state.Diagrams...)
	saveLocked()
	mu.Unlock()
	writeJSON(w, d)
}

// ---------- AI Maintenance Assistant (rule-based fallback, always works offline) ----------
func apiAssistant(w http.ResponseWriter, r *http.Request) {
	var req struct{ Question string `json:"question"` }
	readJSON(r, &req)
	q := strings.ToLower(req.Question)
	mu.Lock()
	defer mu.Unlock()
	sorted := append([]*Machine{}, state.Machines...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].FailureProb > sorted[j].FailureProb })
	var ans string
	// machine-specific?
	var target *Machine
	for _, m := range state.Machines {
		if strings.Contains(q, strings.ToLower(m.ID)) || strings.Contains(q, strings.ToLower(m.Type)) {
			target = m
			break
		}
	}
	switch {
	case strings.Contains(q, "highest") || strings.Contains(q, "risk") || strings.Contains(q, "which machine"):
		ans = "Highest failure risk right now (simulated sensors):\n"
		for i, m := range sorted {
			if i >= 5 {
				break
			}
			ans += fmt.Sprintf("%d. %s (%s) — failure probability %.0f%%, health %.0f%%, temp %.0f°C, vibration %.1f mm/s, status %s.\n", i+1, m.Name, m.ID, m.FailureProb*100, m.Health, m.Temp, m.Vibration, m.Status)
		}
	case strings.Contains(q, "maintenance") || strings.Contains(q, "schedule") || strings.Contains(q, "this week"):
		ans = "Recommended maintenance priorities:\n"
		n := 0
		for _, m := range sorted {
			if m.Health < 75 && n < 5 {
				ans += fmt.Sprintf("- %s (%s): health %.0f%% — %s\n", m.Name, m.ID, m.Health, recommendation(m))
				n++
			}
		}
		if n == 0 {
			ans += "- No machine is below 75% health. Keep routine inspection this week.\n"
		}
	case target != nil:
		ans = fmt.Sprintf("%s (%s, %s zone) is %s. Health %.0f%%, failure probability %.0f%%, anomaly score %.2f. Temperature %.1f°C, vibration %.2f mm/s, pressure %.1f bar, RPM %.0f, load %.0f%%.",
			target.Name, target.ID, target.Zone, target.Status, target.Health, target.FailureProb*100, target.Anomaly, target.Temp, target.Vibration, target.Pressure, target.RPM, target.Load*100)
		if target.Fault != "" {
			ans += fmt.Sprintf(" Active injected fault: %s.", strings.ReplaceAll(target.Fault, "_", " "))
		}
		ans += "\nRecommendation: " + recommendation(target)
		if target.RULHours > 0 {
			ans += fmt.Sprintf("\nEstimated remaining useful life: ~%.0f hours (degradation-based estimate, not a validated RUL model).", target.RULHours)
		}
	default:
		active := 0
		for _, a := range state.Alerts {
			if a.Status == "active" {
				active++
			}
		}
		ans = fmt.Sprintf("Factory status: %d machines, %d active alerts. Highest risk is %s at %.0f%% failure probability. Ask me about a machine ID (e.g. MTR-001), highest risk, or what maintenance to schedule.",
			len(state.Machines), active, sorted[0].Name, sorted[0].FailureProb*100)
	}
	writeJSON(w, map[string]string{"answer": ans, "engine": "rule-based (offline). Configure an LLM key in Settings for generative answers."})
}

func recommendation(m *Machine) string {
	switch {
	case m.Vibration > 6:
		return "Inspect bearings, coupling alignment and mounting bolts; schedule vibration analysis before next shift."
	case m.Temp > 85:
		return "Check cooling airflow/fan, lubrication level and overload; reduce load until temperature normalises."
	case m.Pressure < 2.5:
		return "Check for leaks, valve position and pump cavitation; verify suction line and filters."
	case m.Health < 50:
		return "Create an urgent work order, plan a controlled shutdown and inspect the drive train."
	case m.ToolWear > 180:
		return "Tool wear is high — schedule tool replacement and verify torque settings."
	default:
		return "Continue monitoring; no immediate intervention required."
	}
}

// ---------- Alerts / tasks / reports / assets ----------
func apiAlerts(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Action string `json:"action"`
		ID     string `json:"id"`
	}
	readJSON(r, &req)
	mu.Lock()
	defer mu.Unlock()
	for _, a := range state.Alerts {
		if a.ID == req.ID {
			if req.Action == "ack" {
				a.Status = "acknowledged"
			}
			if req.Action == "resolve" {
				a.Status = "resolved"
			}
			if req.Action == "task" {
				a.Status = "acknowledged"
				state.Tasks = append([]*Task{{ID: nextID("WO"), MachineID: a.MachineID, Title: "Investigate: " + a.Title, Priority: a.Severity, Status: "open", CreatedAt: time.Now()}}, state.Tasks...)
			}
		}
	}
	saveLocked()
	writeJSON(w, map[string]bool{"ok": true})
}

func apiTasks(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Action    string `json:"action"`
		ID        string `json:"id"`
		MachineID string `json:"machineId"`
		Title     string `json:"title"`
		Priority  string `json:"priority"`
	}
	readJSON(r, &req)
	mu.Lock()
	defer mu.Unlock()
	if req.Action == "create" {
		if req.Title == "" {
			req.Title = "Maintenance inspection"
		}
		if req.Priority == "" {
			req.Priority = "Medium"
		}
		state.Tasks = append([]*Task{{ID: nextID("WO"), MachineID: req.MachineID, Title: req.Title, Priority: req.Priority, Status: "open", CreatedAt: time.Now()}}, state.Tasks...)
	}
	if req.Action == "complete" {
		for _, t := range state.Tasks {
			if t.ID == req.ID {
				t.Status = "done"
				if m := findMachine(t.MachineID); m != nil {
					m.Degradation = math.Max(0, m.Degradation-0.35)
					m.Fault = ""
					m.Vibration = 2.2
					m.Temp = 58
				}
			}
		}
	}
	saveLocked()
	writeJSON(w, map[string]bool{"ok": true})
}

func apiReportCSV(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", "attachment; filename=industrix-report.csv")
	cw := csv.NewWriter(w)
	cw.Write([]string{"Machine ID", "Name", "Type", "Zone", "Status", "Health %", "Failure Prob %", "Anomaly", "Temp C", "Vibration mm/s", "Pressure bar", "RPM", "Load %", "Power kW", "Recommendation", "Data mode"})
	for _, m := range state.Machines {
		cw.Write([]string{m.ID, m.Name, m.Type, m.Zone, m.Status, f(m.Health), f(m.FailureProb * 100), f(m.Anomaly), f(m.Temp), f(m.Vibration), f(m.Pressure), f(m.RPM), f(m.Load * 100), f(m.PowerKW), recommendation(m), "simulated"})
	}
	cw.Flush()
}
func f(v float64) string { return strconv.FormatFloat(v, 'f', 2, 64) }

func apiAssets(w http.ResponseWriter, r *http.Request) {
	type Asset struct {
		Name, Category, Format, License, Animation string
		Polygons                                   int
	}
	cats := map[string][]string{
		"Machines":       {"Electric Motor", "Centrifugal Pump", "Air Compressor", "CNC Machine", "Robotic Arm", "Conveyor Belt", "Gearbox", "Industrial Press", "Boiler", "Turbine", "Generator", "Industrial Fan", "Mixer", "Packaging Machine"},
		"Components":     {"Bearing", "Shaft", "Gear", "Pulley", "Coupling", "Impeller", "Valve", "Pipe + Flange", "Pressure Vessel", "Heat Exchanger"},
		"Infrastructure": {"Factory Building", "Storage Rack", "Electrical Panel", "Transformer", "Control Room", "Loading Dock", "Walkway + Railing", "HVAC Unit"},
		"Safety":         {"Fire Extinguisher", "Emergency Stop", "Safety Barrier", "Forklift", "AGV", "Warning Sign"},
		"Sensors / IoT":  {"Temperature Sensor", "Vibration Sensor", "Pressure Sensor", "Flow Sensor", "PLC Cabinet", "IoT Edge Gateway"},
	}
	var out []Asset
	for cat, names := range cats {
		for _, n := range names {
			out = append(out, Asset{n, cat, "Procedural 3D (built-in) / GLB import supported", "Built-in procedural — no external license", "State-driven", 800 + rng.Intn(6000)})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Category+out[i].Name < out[j].Category+out[j].Name })
	writeJSON(w, out)
}

func main() {
	portFlag := flag.Int("port", 8765, "port to listen on")
	noBrowser := flag.Bool("no-browser", false, "do not open the browser automatically")
	flag.Parse()
	loadState()
	go func() {
		for {
			time.Sleep(time.Second)
			simulateTick()
		}
	}()
	mux := http.NewServeMux()
	sub, _ := fs.Sub(webFS, "web")
	mux.Handle("/", http.FileServer(http.FS(sub)))
	mux.HandleFunc("/api/state", apiState)
	mux.HandleFunc("/api/sim", apiSim)
	mux.HandleFunc("/api/machines", apiMachines)
	mux.HandleFunc("/api/layout", apiLayout)
	mux.HandleFunc("/api/datasets", apiDatasets)
	mux.HandleFunc("/api/datasets/upload", apiUploadDataset)
	mux.HandleFunc("/api/train", apiTrain)
	mux.HandleFunc("/api/diagram", apiDiagram)
	mux.HandleFunc("/api/assistant", apiAssistant)
	mux.HandleFunc("/api/alerts", apiAlerts)
	mux.HandleFunc("/api/tasks", apiTasks)
	mux.HandleFunc("/api/report.csv", apiReportCSV)
	mux.HandleFunc("/api/assets", apiAssets)

	port := *portFlag
	var ln net.Listener
	var err error
	for tries := 0; tries < 20; tries++ {
		ln, err = net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
		if err == nil {
			break
		}
		port++
	}
	if err != nil {
		fmt.Println("Could not find a free port:", err)
		os.Exit(1)
	}
	url := fmt.Sprintf("http://127.0.0.1:%d", port)
	fmt.Println("==================================================")
	fmt.Println("  INDUSTRIX AI — Industrial Digital Twin Platform")
	fmt.Println("  Running at:", url)
	fmt.Println("  Data file :", dataFile)
	fmt.Println("  Press Ctrl+C to stop.")
	fmt.Println("==================================================")
	if !*noBrowser {
		go func() {
			time.Sleep(600 * time.Millisecond)
			switch runtime.GOOS {
			case "windows":
				exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
			case "darwin":
				exec.Command("open", url).Start()
			default:
				exec.Command("xdg-open", url).Start()
			}
		}()
	}
	http.Serve(ln, mux)
}
