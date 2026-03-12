# ⛲ Wishing Well

![Go](https://img.shields.io/badge/Go-1.24+-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Fiber](https://img.shields.io/badge/Fiber-v2-00ACD7?style=for-the-badge&logo=go&logoColor=white)
![SQLite](https://img.shields.io/badge/SQLite-Pure_Go-003B57?style=for-the-badge&logo=sqlite&logoColor=white)
![Tailwind CSS](https://img.shields.io/badge/Tailwind-3.x-38B2AC?style=for-the-badge&logo=tailwind-css&logoColor=white)
![Alpine.js](https://img.shields.io/badge/Alpine.js-3.x-8BC0D0?style=for-the-badge&logo=alpine.js&logoColor=white)
![Render](https://img.shields.io/badge/Deploy%20on-Render-46E3B7?style=for-the-badge&logo=render)

✨ Digital wishing well with animated coin toss, SVG splash effects, and mystical atmosphere. Toss a coin, make a wish, and discover wishes from others.

## ✨ Features

- 💰 Animated coin toss with 3D rotation effect
- 💧 SVG splash and ripple water animations
- 🥇🥈🥉 Three coin types: Gold, Silver, Copper
- 🗃️ Persistent wishes stored in SQLite
- 🎲 Discover random wishes from the well
- 🌟 Twinkling stars background
- ✨ Floating sparkle particles
- ⚡ Real-time character counter with validation
- 🔄 Full async experience without page reloads
- 📱 Mobile responsive design
- ✅ Pure Go SQLite (no CGO required)

## 🛠️ Tech Stack

| Component | Technology |
|-----------|------------|
| Backend | Go + Fiber v2 |
| Database | GORM + Pure Go SQLite |
| Frontend | Alpine.js + Tailwind CSS |
| Animations | SVG + CSS |

## 🚀 Quick Start

Clone the repository:

```bash
git clone https://github.com/smart-developer1791/go-wishing-well.git
cd go-wishing-well
```

Install dependencies and run:

```bash
go mod tidy
go run .
```

Open http://localhost:3000

## 🔌 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/` | Main page |
| POST | `/api/wish` | Add new wish |
| GET | `/api/random` | Get random wish |
| GET | `/api/stats` | Get coin statistics |

## 📁 Project Structure

```text
go-wishing-well/
|-- main.go           # Fiber server, routes, GORM models
|-- templates/
|   `-- index.html    # Alpine.js + Tailwind UI
|-- go.mod
|-- render.yaml       # Render deployment config
`-- README.md
```

## ⚙️ Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `3000` | Server port |

## 🗄️ Database Schema

```text
wishes
|-- id          (uint, primary key)
|-- text        (string, max 500)
|-- coin_type   (string: gold/silver/copper)
`-- created_at  (timestamp)
```

## 🎨 Visual Effects

- **Stars**: 50 randomly positioned twinkling stars
- **Sparkles**: 8 floating particles rising from the well
- **Coin Fall**: 3D rotating coin with 1.2s animation
- **Splash**: Expanding ellipse on water surface
- **Ripples**: 3 sequential water ripples

---

## 🚢 Deploy in 10 seconds

[![Deploy to Render](https://render.com/images/deploy-to-render-button.svg)](https://render.com/deploy)
