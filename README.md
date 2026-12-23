<div align="center">

<img src="docs/assets/hero-3d.svg" alt="INDUSTRIX AI — rotating 3D digital twin core with floating glass KPI cards" width="100%"/>

<img src="https://readme-typing-svg.demolab.com?font=Fira+Code&size=19&pause=900&color=22D3EE&center=true&vCenter=true&width=760&lines=Watch+your+factory+live+in+3D+%F0%9F%8F%AD;Inject+a+fault.+Watch+AI+predict+the+failure+%F0%9F%A7%A0;Create+a+work+order.+Heal+the+machine+%F0%9F%94%A7;One+double-click+.exe+%E2%80%94+zero+setup+%E2%9A%A1" alt="Typing animation"/>

### 🏭 One double-click. A living 3D factory that predicts its own failures.

**Interactive 3D digital twin · live sensor simulation · real ML predictive maintenance · diagram studio**
<br/>in a single self-contained Windows `.exe` — **zero installation, zero dependencies.**

<br/>

[![Platform](https://img.shields.io/badge/platform-Windows%2011-0078D6?style=for-the-badge&logo=windows&logoColor=white)](#-run-it-in-30-seconds)
[![Go](https://img.shields.io/badge/built%20with-Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)](#-architecture)
[![ML](https://img.shields.io/badge/Random%20Forest-F1%200.755%20·%20ROC--AUC%200.979-22c55e?style=for-the-badge)](#-machine-learning-center)
[![Dataset](https://img.shields.io/badge/dataset-AI4I%202020%20(UCI)-f59e0b?style=for-the-badge)](#-dataset-center)
[![License](https://img.shields.io/badge/license-MIT-a78bfa?style=for-the-badge)](LICENSE)

[**▶ Run it**](#-run-it-in-30-seconds) · [**🎬 2-minute demo**](#-try-the-2-minute-demo) · [**⭐ Features**](#-key-features) · [**🧠 ML results**](#-machine-learning-center) · [**🏗 Architecture**](#-architecture) · [**❓ FAQ**](#-faq)

</div>

---

## 🤔 What is INDUSTRIX AI?

Imagine a factory where every motor, pump, conveyor and robot arm has a **live digital copy** —
you can watch it run in 3D, inject a fault, see its temperature and vibration climb,
watch an **AI model raise its failure probability**, get an alert, create a maintenance
work order, complete it, and watch the machine heal. That is INDUSTRIX AI.

| 🎯 Problem | 💡 INDUSTRIX AI answer |
|---|---|
| Machines fail without warning | ML model trained on **real industrial data** scores every machine live |
| Factory monitoring tools need heavy setup | **One `.exe`** — no Python, Node, database or Docker to install |
| Dashboards are static charts | **Animated 3D twin** — machines shake, overheat and change colour as faults develop |
| Engineering docs take hours | **Diagram Studio** generates architecture / IoT / ML diagrams from a sentence |

<div align="center">
<img src="docs/assets/hero.svg" alt="Animated 3D factory floor — conveyor, motor, CNC, pump, turbine, robot arm" width="100%"/>
</div>

<div align="center">
<img src="docs/assets/architecture.svg" alt="How INDUSTRIX AI works" width="92%"/>
</div>

```mermaid
flowchart LR
    A["🏭 3D Factory<br/>Digital Twin"] --> B["📡 Sensor Simulation<br/>temp · vibration · RPM"]
    B --> C["🧠 ML Model<br/>failure probability"]
    C --> D{"Risk high?"}
    D -- Yes --> E["🚨 Alert +<br/>Work Order"]
    E --> F["🔧 Maintenance<br/>machine repaired"]
    F --> A
    D -- No --> A
    G["🗄 AI4I 2020 Dataset<br/>10,000 real rows"] --> C
    style A fill:#0e2a4a,stroke:#22d3ee,color:#fff
    style C fill:#123a2a,stroke:#22c55e,color:#fff
    style E fill:#3a1a1a,stroke:#ef4444,color:#fff
    style G fill:#2a2140,stroke:#a78bfa,color:#fff
```

---

## ▶ Run it in 30 seconds

> **Windows (easiest):** download the exe from the
> [**Actions tab → latest “Build Windows EXE” run → INDUSTRIX-AI-Windows artifact**](../../actions),
> unzip, and double-click **`INDUSTRIX-AI.exe`** (or `START-INDUSTRIX-AI.bat`).
> Your browser opens automatically at `http://127.0.0.1:8765`. 🎉

<details>
<summary><b>🪟 Windows — build it yourself (auto-installs everything)</b></summary>

```powershell
git clone https://github.com/Manojrex/INDUSTRIX-AI.git
cd INDUSTRIX-AI
powershell -ExecutionPolicy Bypass -File scripts\build_exe.ps1 -Run
```

The script installs Go via `winget` if missing, builds `INDUSTRIX-AI.exe`, and starts it.
After that, just double-click the exe. Keep the console window open; `Ctrl+C` stops it.
Port busy? The app auto-picks the next free port, or run `INDUSTRIX-AI.exe -port 9000`.
</details>

<details>
<summary><b>🐳 Docker (any OS)</b></summary>

```bash
docker compose up --build
# open http://127.0.0.1:8765
```
</details>

<details>
<summary><b>💻 From source (Go 1.23+)</b></summary>

```bash
go run .            # run
go test ./... -v    # automated tests
```
</details>

<details>
<summary><b>🎮 Just want to play with the 3D factory in your browser?</b></summary>

Open [`docs/index.html`](docs/index.html) — a standalone interactive teaser
(drag to orbit, click a machine, inject faults). Enable **GitHub Pages**
(Settings → Pages → `main` branch, `/docs` folder) to host it as a live demo link.
</details>

---

## 🎬 Try the 2-minute demo

| Step | Do this | Watch this happen |
|---|---|---|
| 1️⃣ | **ML Center → Train model** (Random Forest) | Real training on 10,000 AI4I rows in ~4 s, with F1 / ROC-AUC / confusion matrix |
| 2️⃣ | **Digital Twin → select `MTR-001` → inject 🔥 Overheating** | Temperature climbs, health falls, failure % rises, machine turns 🟡→🟠→🔴 |
| 3️⃣ | Open **Alerts** | A deduplicated **High** alert with the exact sensor values |
| 4️⃣ | **Create work order → Maintenance → Complete ✓** | Machine is repaired and recovers live in 3D |
| 5️⃣ | **Factory Designer** → type your own factory | *"6 conveyor belts, 4 robotic arms, 3 motors, 2 compressors"* → new 3D factory |
| 6️⃣ | **Diagram Studio → Generate** | Editable Mermaid architecture diagram, copy-ready for draw.io |
| 7️⃣ | **Reports → Download CSV** | Full machine-health report for Excel / print-to-PDF |

---

## ⭐ Key features

### 🏭 Interactive 3D Factory Digital Twin
Animated isometric factory — floor zones, racks, pipes, lighting — with **14 machine types**,
each animated by its real operating state: spinning motor shafts, moving conveyor packages,
robotic-arm pick-and-place, rotating turbine/fan blades, pump flow particles, CNC screens,
and **vibration shake** on degraded machines. Drag to orbit, scroll to zoom, click to inspect,
camera presets + full-screen. Status colours: 🟢 normal · 🟡 warning · 🟠 degraded · 🔴 critical · ⚪ offline.

### 📡 Live Sensor Simulation Engine
Physically-linked sensors per machine — temperature, vibration, pressure, flow, RPM, torque,
tool wear, current, voltage, power, humidity, load — with **15 fault modes**: bearing wear,
overheating, cooling failure, cavitation, pressure loss, overload, conveyor jam, degradation,
sensor failure, sudden failure, offline, maintenance, repair. Speed control, pause, emergency stop.
*All sensor data is clearly labelled **simulated** — never presented as real hardware.*

### 🧠 Machine Learning Center
- **Real public data bundled in the exe:** AI4I 2020 Predictive Maintenance (UCI, 10,000 rows, CC BY 4.0)
- **Three models implemented from scratch** (no ML libraries): Random Forest (CART bagging),
  class-weighted Logistic Regression, Gradient Boosting
- Honest evaluation: 80/20 split · accuracy · precision · recall · **F1** · **ROC-AUC** ·
  confusion matrix · feature importance. Failure-mode columns excluded to prevent label leakage
- After training, **live machines are scored by the trained model**
- Upload your own CSV and train on it

<div align="center">
<img src="docs/assets/ml-results.svg" alt="Animated ML results chart" width="92%"/>
</div>

| Model | Accuracy | Precision | Recall | F1 | ROC-AUC |
|---|---|---|---|---|---|
| 🌲 **Random Forest** | **98.7%** | 85.1% | 67.8% | **0.755** | **0.979** |
| 📈 Logistic Regression | 81.1% | 11.6% | 81.4% | 0.203 | 0.889 |

> Failures are only ~3.4% of AI4I rows, so **F1/recall matter more than accuracy** —
> a model that never predicts failure would still score ~96.6% accuracy and be useless.

### 🔮 Predictive Maintenance + AI Assistant
Machines ranked by failure probability, with health score, anomaly score and RUL estimate kept
as **separate** values (RUL is a labelled degradation estimate, not a validated C-MAPSS model).
Ask the offline assistant: *"Which machines have the highest failure risk?"* ·
*"Why is MTR-001 showing high vibration?"* · *"What maintenance should I schedule this week?"*

### ✦ AI Factory Layout Generator
Describe a factory in plain English → inventory, zones, machine IDs and the 3D scene are generated
automatically. **9 templates:** automotive, electronics, food, chemical, textile, steel, pharma,
water treatment, general manufacturing. 2D floor plan and 3D view stay in sync.

### 📐 Diagram Studio
Generate editable **Mermaid** diagrams — system architecture, IoT/MQTT, ML pipeline, database ER,
sequence, machine state — and paste them into [mermaid.live](https://mermaid.live), GitHub markdown,
or draw.io (Arrange → Insert → Advanced → Mermaid) to export PNG/SVG/PDF.

### 🚨 Alerts · 🔧 Maintenance · 📄 Reports
Deduplicated alert center (acknowledge / resolve / create work order), maintenance work orders
that actually repair machines in the simulation, one-click CSV + print-to-PDF reports.
Everything auto-saves to `industrix-data.json` next to the exe — delete it to reset.

### 🗄 Dataset Center & 🧩 Asset Library
Catalogue with source/licence/availability (AI4I bundled · NASA C-MAPSS · Bosch/Kaggle),
CSV upload with automatic inspection (missing values, duplicates, label distribution),
and a searchable 3D asset library you can add straight onto the factory floor.

---

## 🏗 Architecture

| Layer | Implementation |
|---|---|
| Backend | Go (standard library only) — REST API, simulation engine, persistence |
| Frontend | HTML/CSS/JavaScript embedded in the binary; custom isometric 3D renderer (canvas), live charts |
| ML | Pure-Go Logistic Regression, Random Forest (CART), Gradient Boosting; ROC-AUC/F1/confusion-matrix evaluation |
| Data | AI4I 2020 CSV embedded; user CSV upload; JSON persistence (`industrix-data.json`) |
| Packaging | Single static Windows `.exe` (cross-compiled, CGO-free); Dockerfile + docker-compose included |

**Why not React + FastAPI + PostgreSQL + Redis + PyTorch?** That stack needs five
services installed and running before the first screen appears. This build keeps the
same product surface (digital twin, simulation, ML, alerts, diagrams, datasets,
reports) in one double-click file with zero setup — the right trade-off for a demo /
portfolio / college submission. The API is REST/JSON, so a React frontend or a
PostgreSQL/MQTT backend can be swapped in later without changing the product design.

### Project structure
```
INDUSTRIX-AI/
├── INDUSTRIX-AI.exe          ← double-click to run (Windows)
├── START-INDUSTRIX-AI.bat    ← auto-builds the exe if missing, then runs it
├── README.md                 ← this file
├── main.go                   ← server, simulation engine, REST API, diagrams, assistant
├── ml.go                     ← ML models + evaluation (pure Go)
├── models.go                 ← domain types (Machine, Alert, Task, Dataset, …)
├── ml_test.go                ← automated tests (ML quality + fault simulation)
├── web/                      ← frontend (index.html, styles.css, app.js)
├── datasets/ai4i2020.csv     ← AI4I 2020 dataset (UCI, CC BY 4.0)
├── scripts/                  ← build_exe.ps1, start.ps1, test.ps1
├── docs/                     ← animated README art + interactive browser demo
├── .github/workflows/        ← CI: tests + builds the Windows exe on every push
├── Dockerfile / docker-compose.yml / .env.example
└── industrix-data.json       ← created on first run (your saved factory)
```

### API (for developers)
`GET /api/state` · `POST /api/sim` · `POST /api/machines` · `POST /api/layout` ·
`GET /api/datasets` · `POST /api/datasets/upload` · `POST /api/train` ·
`POST /api/diagram` · `POST /api/assistant` · `POST /api/alerts` ·
`POST /api/tasks` · `GET /api/report.csv` · `GET /api/assets`

---

## 🔌 Connecting real hardware (roadmap interface)
The simulation engine is the data source today. To connect real machines, replace the
tick source with an MQTT subscriber (e.g. Eclipse Paho) or OPC UA client that writes
the same sensor fields (`temp, vibration, pressure, rpm, …`) per machine ID — the
digital twin, ML scoring, alerts and reports work unchanged. Simulated mode,
historical-dataset mode and real-device mode must always stay clearly separated in
the UI, as they are here.

## 📚 Data sources & licences
- AI4I 2020 Predictive Maintenance — UCI ML Repository, CC BY 4.0 —
  https://archive.ics.uci.edu/dataset/601/ai4i+2020+predictive+maintenance+dataset
- NASA C-MAPSS Turbofan Degradation — NASA Prognostics Data Repository —
  https://www.nasa.gov/intelligent-systems-division/discovery-and-systems-health/pcoe/pcoe-data-set-repository/
- Bosch Production Line Performance — Kaggle (login required) —
  https://www.kaggle.com/c/bosch-production-line-performance/data
- 3D asset sources for future GLB packs (check each licence): Kenney (CC0),
  Poly Haven (CC0), Khronos glTF Sample Assets, Sketchfab

## 🛠 Troubleshooting
- **Windows SmartScreen warning** — the exe is unsigned (normal for self-built apps).
  Click *More info → Run anyway*.
- **Browser didn't open** — open the URL printed in the console window manually
  (usually http://127.0.0.1:8765).
- **Port already in use** — the app auto-selects the next free port; or run
  `INDUSTRIX-AI.exe -port 9000`.
- **Reset everything** — stop the app, delete `industrix-data.json`, start again.
- **Antivirus flags the exe** — unsigned Go binaries are sometimes flagged by
  heuristics. Rebuild it yourself with `scripts\build_exe.ps1` from the included
  source if you prefer a locally-built binary.

## ✅ Verification performed
- `go vet` clean; `go test ./...` passes (ML quality on real AI4I data, fault
  simulation raises temperature + generates alerts, ROC-AUC correctness)
- End-to-end API test: state → train Random Forest (F1 ≈ 0.75, ROC-AUC ≈ 0.98) →
  inject overheating fault → machine degrades + alert fires → layout generation
  from natural language → diagram generation → CSV report export

## 🛠 Tech stack

<div align="center">

<img src="https://skillicons.dev/icons?i=go,js,html,css,docker,github,git,vscode,windows,linux&theme=dark" alt="Tech stack icons"/>

<br/><br/>

<img src="https://github-readme-stats.vercel.app/api/pin/?username=Manojrex&repo=INDUSTRIX-AI&theme=tokyonight&hide_border=true" alt="INDUSTRIX-AI repo card"/>
<img src="https://github-readme-stats.vercel.app/api/top-langs/?username=Manojrex&layout=compact&theme=tokyonight&hide_border=true" alt="Top languages"/>

</div>

| Layer | Technology |
|---|---|
| ⚙️ Backend + simulation + ML | **Go** (standard library only — zero dependencies) |
| 🎨 Frontend | HTML · CSS · JavaScript · custom isometric **3D canvas renderer** |
| 🧠 Machine learning | Pure-Go Random Forest · Logistic Regression · Gradient Boosting |
| 🗄 Data | AI4I 2020 (UCI) embedded · CSV upload · JSON persistence |
| 📦 Packaging | Single Windows `.exe` · GitHub Actions CI · Docker |

---

## ❓ FAQ

<details>
<summary><b>Windows SmartScreen says “unknown publisher” — is it safe?</b></summary>

The exe is unsigned (normal for self-built apps), so SmartScreen warns once.
Click **More info → Run anyway**. Prefer not to trust a binary? Build it yourself
from this source with `scripts\build_exe.ps1` — that's exactly what the GitHub
Actions workflow does on every push.
</details>

<details>
<summary><b>Is the sensor data real?</b></summary>

No — sensors are **simulated** and labelled as such everywhere in the UI.
The **ML training data is real** (AI4I 2020, UCI). To connect real hardware,
feed the same sensor fields from an MQTT/OPC UA source — see
“Connecting real hardware” above.
</details>

<details>
<summary><b>Why Go instead of React + FastAPI + PostgreSQL?</b></summary>

That stack needs five services installed before the first screen appears.
This build keeps the same product surface in **one double-click file with zero
setup** — the right trade-off for a demo, portfolio or college submission.
The REST/JSON API means a React frontend or PostgreSQL/MQTT backend can be
swapped in later without changing the product design.
</details>

<details>
<summary><b>How do I reset the factory?</b></summary>

Stop the app, delete `industrix-data.json` next to the exe, start again.
</details>

---

<div align="center">

### ⭐ If this project helped you understand digital twins + predictive maintenance, star the repo!

Built by **[Manoj N](https://github.com/Manojrex)** · Bengaluru, India 🇮🇳
<br/><sub>INDUSTRIX AI — Autonomous Industrial Digital Twin, Predictive Maintenance, 3D Factory Simulation & AI Engineering Platform</sub>

</div>

<img src="docs/assets/wave.svg" alt="Animated wave footer" width="100%"/>
