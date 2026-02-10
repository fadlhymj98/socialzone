# 🌏 Social Zone

**Ruang Publik Digital Berbasis Zona**

Social Zone adalah platform sosial nasional berbasis wilayah dan **Decentralized Identity (DID)**.  
Tanpa password. Tanpa nama asli. Tanpa alamat detail.  
Pengguna berinteraksi sebagai **warga zona**, bukan sebagai objek data.

---

## ✨ Prinsip Utama

- 🔐 **Privacy by Design** — Tidak menyimpan nama asli, alamat, atau desa
- 🆔 **Decentralized Identity (DID)** — Login pakai signature, bukan password
- 🌍 **Berbasis Zona** — Diskusi relevan dari kecamatan hingga nasional
- 🏆 **Reputasi Nyata** — Rank dari kontribusi, bukan follower
- ⛓️ **Integrity First** — Data penting di-anchor ke blockchain

---

## 🧭 Struktur Wilayah (FINAL)

```
Negara
 └── Zona (Barat / Timur)
      └── Provinsi
           └── Kabupaten
                └── Kecamatan
```

❌ Desa / RT / RW **DILARANG TOTAL**

---

## 👤 Identitas Pengguna

- Username otomatis & unik  
  Format: `@zone_xxxx`
- Username **tidak bisa diubah**
- Tidak ada:
  - Password
  - Email wajib
  - Nomor HP
- Login menggunakan **DID (ed25519 signature)**

---

## 🧩 Fitur Utama

### 🔐 Authentication (DID-based)
- Challenge–response
- Signature verification
- Stateless JWT

### 📰 Feed Nasional Berlapis
- Kecamatan
- Kabupaten
- Provinsi
- Zona
- Nasional

> Feed selalu kontekstual, tidak acak, dan tidak viral-driven.

### 🏆 Rank Engine
Rank berdasarkan kontribusi:
- Post berkualitas
- Diskusi sehat
- Aktivitas wilayah

Contoh level:
- Member
- Kontributor
- Penggerak
- Moderator
- Tokoh Zona

### 🌐 Web UI
- Go HTML Template
- HTMX (tanpa React/Vue)
- Server-side rendering
- Cepat & hemat resource

### 📱 Mobile Ready
- REST API JSON
- Stateless
- Siap Flutter / React Native

### ⛓️ Blockchain Layer (Anchor)
- Hash snapshot post
- Hash snapshot rank
- Tidak menyimpan data mentah di blockchain

---

## 🏗️ Tech Stack

- **Backend:** Golang
- **Web UI:** Go Templates + HTMX
- **Database:** PostgreSQL
- **Crypto:** ed25519
- **Identity:** DID (did:key)
- **Blockchain:** L2 / Anchor-ready

---

## 📁 Struktur Project

```
socialzone/
├── main.go
├── handlers/
├── services/
├── models/
├── routes/
├── web/
│   ├── templates/
│   └── static/
└── db/
```

---

## 🔌 API (v1)

**Base URL**
```
/api/v1
```

### Auth
```
POST /auth/challenge
POST /auth/verify
```

### User
```
GET /users/me
GET /users/{username}
```

### Feed
```
GET /feed?scope=district|zone|national
```

### Post
```
POST /posts
GET  /posts/{id}
```

### Rank
```
GET /ranks?scope=zone
```

---

## 🛡️ Keamanan & Privasi

- Tidak ada password database
- Tidak ada alamat detail
- Tidak ada desa
- Identitas = kriptografi
- Didesain anti-doxxing sejak awal

---

## 📜 Manifesto Singkat

> Identitas adalah hak, bukan properti platform.  
> Zona lebih penting dari viralitas.  
> Reputasi dibangun, bukan dibeli.  
> Blockchain digunakan sebagai penjaga integritas, bukan gimmick.

---

## 🗺️ Roadmap Singkat

- ✅ Core backend & API
- 🔄 DID Wallet & Verifiable Credential
- 🔄 Blockchain anchoring
- 🔜 Governance berbasis reputasi
- 🔜 Interoperabilitas lintas aplikasi

---

## 📄 Lisensi

Disarankan:
- **AGPLv3** — untuk infrastruktur publik
- **Apache 2.0** — untuk adopsi luas

---

## 🤝 Kontribusi

Social Zone terbuka untuk:
- Backend engineer
- Cryptography engineer
- UI/UX sederhana & aksesibel
- Peneliti identitas digital

Pull request dan diskusi sangat diterima.

---

## 🌏 Penutup

Social Zone bukan sekadar aplikasi sosial.  
Ini adalah **pondasi ruang publik digital**.

Jika negara punya wilayah,  
internet juga butuh zona.
