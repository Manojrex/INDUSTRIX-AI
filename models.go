package main

import "time"

type Machine struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Type        string  `json:"type"`
	Zone        string  `json:"zone"`
	X           float64 `json:"x"`
	Y           float64 `json:"y"`
	Rotation    float64 `json:"rotation"`
	Status      string  `json:"status"` // running, idle, offline, maintenance, critical, warning, degraded
	Fault       string  `json:"fault"`
	Load        float64 `json:"load"`
	Health      float64 `json:"health"`
	FailureProb float64 `json:"failureProb"`
	Anomaly     float64 `json:"anomaly"`
	RULHours    float64 `json:"rulHours"`
	Temp        float64 `json:"temp"`
	Vibration   float64 `json:"vibration"`
	Pressure    float64 `json:"pressure"`
	RPM         float64 `json:"rpm"`
	Torque      float64 `json:"torque"`
	ToolWear    float64 `json:"toolWear"`
	Current     float64 `json:"current"`
	Voltage     float64 `json:"voltage"`
	PowerKW     float64 `json:"powerKW"`
	Humidity    float64 `json:"humidity"`
	Flow        float64 `json:"flow"`
	Hours       float64 `json:"hours"`
	Degradation float64 `json:"degradation"`
	History     []Point `json:"history"`
}

type Point struct {
	T         int64   `json:"t"`
	Temp      float64 `json:"temp"`
	Vibration float64 `json:"vibration"`
	Health    float64 `json:"health"`
	Failure   float64 `json:"failure"`
	Power     float64 `json:"power"`
}

type Alert struct {
	ID        string    `json:"id"`
	MachineID string    `json:"machineId"`
	Severity  string    `json:"severity"`
	Title     string    `json:"title"`
	Detail    string    `json:"detail"`
	Status    string    `json:"status"` // active, acknowledged, resolved
	CreatedAt time.Time `json:"createdAt"`
}

type Task struct {
	ID        string    `json:"id"`
	MachineID string    `json:"machineId"`
	Title     string    `json:"title"`
	Priority  string    `json:"priority"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
}

type Diagram struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Type      string    `json:"type"`
	Mermaid   string    `json:"mermaid"`
	CreatedAt time.Time `json:"createdAt"`
}

type DatasetInfo struct {
	ID          string             `json:"id"`
	Name        string             `json:"name"`
	Source      string             `json:"source"`
	License     string             `json:"license"`
	Rows        int                `json:"rows"`
	Columns     []string           `json:"columns"`
	Missing     map[string]int     `json:"missing"`
	Duplicates  int                `json:"duplicates"`
	LabelCounts map[string]int     `json:"labelCounts,omitempty"`
	Means       map[string]float64 `json:"means,omitempty"`
	DownloadURL string             `json:"downloadUrl,omitempty"`
	Available   string             `json:"available"`
	Preview     [][]string         `json:"preview,omitempty"`
}

type ModelResult struct {
	Name         string             `json:"name"`
	Dataset      string             `json:"dataset"`
	Accuracy     float64            `json:"accuracy"`
	Precision    float64            `json:"precision"`
	Recall       float64            `json:"recall"`
	F1           float64            `json:"f1"`
	ROCAUC       float64            `json:"rocAuc"`
	Confusion    [2][2]int          `json:"confusion"`
	TrainRows    int                `json:"trainRows"`
	TestRows     int                `json:"testRows"`
	DurationMs   int64              `json:"durationMs"`
	Importance   map[string]float64 `json:"importance"`
	TrainedAt    time.Time          `json:"trainedAt"`
	FeatureNames []string           `json:"featureNames"`
}

type SimSettings struct {
	Running bool    `json:"running"`
	Speed   float64 `json:"speed"`
	Noise   float64 `json:"noise"`
	Tick    int64   `json:"tick"`
	Mode    string  `json:"mode"` // simulated (never claimed as real hardware)
}

type State struct {
	FactoryName string       `json:"factoryName"`
	Machines    []*Machine   `json:"machines"`
	Alerts      []*Alert     `json:"alerts"`
	Tasks       []*Task      `json:"tasks"`
	Diagrams    []*Diagram   `json:"diagrams"`
	Models      []ModelResult `json:"models"`
	Sim         SimSettings  `json:"sim"`
}
