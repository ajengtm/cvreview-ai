# 📄 CVReview.ai

A REST API built with **Golang** that uses AI to review engineer CVs based on Indonesian tech industry standards. Powered by **Groq + openai/gpt-oss-120b** — completely free to use.

---

## ✨ Features

- AI-powered CV review based on Indonesian HR standards
- Scoring per category (0–100)
- ATS friendliness check
- CV & Job Description matching
- Quick wins — top 3 actionable improvements
- Free to use via Groq API

---

## 🛠 Tech Stack

- **Language:** Golang
- **Framework:** Gin
- **AI Provider:** [Groq](https://console.groq.com) (Llama 3.3 70B)
- **Format:** REST API

---

## ⚙️ Prerequisites

- Go 1.21+
- Groq API Key → [Get it free here](https://console.groq.com)

---

## 📦 Installation

**1. Clone the repository**
```bash
git clone https://github.com/ajengtyameiranti/cvreview-ai.git
cd cvreview-ai
```

**2. Install dependencies**
```bash
go mod tidy
```

**3. Setup environment variable**

Buat file `.env` di root project:
```env
GROQ_API_KEY=gsk_xxxxxxxxxxxxxxxx
```

> ⚠️ Jangan pernah commit file `.env` ke GitHub. Sudah di-ignore via `.gitignore`.

Cara dapat Groq API Key:
1. Daftar/login di [console.groq.com](https://console.groq.com)
2. Pergi ke **API Keys** → **Create API Key**
3. Copy key dan paste ke file `.env`

---

## ▶️ Running the Server

```bash
export GROQ_API_KEY=gsk_xxxxxxxxxxxxxxxx
go run main.go
```

Server akan berjalan di `http://localhost:8080`

---

## 📡 API Endpoint

### POST `/analyze-cv`

Kirim CV dan (opsional) Job Description untuk mendapatkan review lengkap.

**Request Body:**
```json
{
  "cv_text": "Nama: Ajeng Tya\nEmail: ajeng@gmail.com\n9 tahun pengalaman...",
  "job_description": "Kami mencari Backend Engineer Golang..." 
}
```

> `job_description` bersifat opsional. Jika diisi, AI akan memberikan skor **CV & JD Matching**.

**Response:**
```json
{
  "overall_score": 80,
  "categories": [
    {
      "name": "Personal Information",
      "score": 90,
      "feedback": "Informasi kontak lengkap, namun alamat tidak disertakan"
    },
    {
      "name": "Objective/Summary",
      "score": 60,
      "feedback": "Tidak ada ringkasan singkat tentang pengalaman dan keahlian"
    },
    {
      "name": "Work Experience",
      "score": 85,
      "feedback": "Pengalaman 9 tahun sangat baik, namun kurang detail tentang impact"
    },
    {
      "name": "Tech Stack",
      "score": 70,
      "feedback": "Tambahkan daftar teknologi yang dikuasai"
    },
    {
      "name": "Education",
      "score": 50,
      "feedback": "Tidak ada informasi pendidikan"
    },
    {
      "name": "ATS Friendliness",
      "score": 80,
      "feedback": "CV mudah dibaca, namun kurang optimasi keyword"
    },
    {
      "name": "CV & JD Matching",
      "score": 75,
      "feedback": "Pengalaman relevan, namun kurang bukti spesifik"
    }
  ],
  "quick_wins": [
    "Tambahkan ringkasan singkat tentang pengalaman dan keahlian",
    "Detailkan pengalaman proyek dan teknologi yang digunakan",
    "Optimasi keyword untuk sistem ATS"
  ]
}
```

**Test dengan curl:**
```bash
curl -X POST http://localhost:8080/analyze-cv \
  -H "Content-Type: application/json" \
  -d '{
    "cv_text": "Nama: Ajeng Tya\nEmail: ajeng@gmail.com\n9 tahun pengalaman sebagai Software Engineer...",
    "job_description": "Kami mencari Backend Engineer dengan pengalaman Golang minimum 3 tahun"
  }'
```

---

## 📁 Project Structure

```
cvreview-ai/
├── handlers/
│   └── analyze.go     # CV analysis handler & Groq integration
├── main.go            # Entry point & router
├── go.mod             # Go module definition
├── go.sum             # Dependency checksums
├── .env               # API key (tidak di-commit)
└── .gitignore         # Ignore .env
```

---

## 🔮 Future Improvements

- [ ] Add frontend UI (React/Next.js)
- [ ] Export hasil review ke PDF
- [ ] Support upload file CV (PDF/DOCX)
- [ ] History review per user
- [ ] Multi-language support (EN/ID)
- [ ] Dockerize the application

---

## 👩‍💻 Author

**Ajeng Tya Meiranti**  
[Medium](https://medium.com/@ajengtyameiranti)· [LinkedIn](https://www.linkedin.com/in/ajeng-tya-meiranti-a562a7101/)