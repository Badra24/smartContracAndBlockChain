# Smart Contract & Blockchain Payment Gateway

Project ini adalah implementasi **Full Stack Decentralized Application (dApp)** sederhana yang memungkinkan pengguna melakukan pembayaran ETH, yang kemudian dideteksi oleh Backend secara otomatis.

## 📂 Struktur Project

- **`contracts/`**: Smart Contract (Solidity) & Environment Hardhat.
- **`blockchain-backend/`**:
    - **Backend (Go)**: API Server & Blockchain Event Listener/Scanner.
    - **Database**: PostgreSQL Schema.
    - **Frontend**: Halaman pembayaran sederhana (Vanilla JS).

---

## 🚀 Cara Menjalankan (Step-by-Step)

### Prasyarat
- **Node.js** & **NPM**
- **Go** (Golang)
- **PostgreSQL**
- **MetaMask** (Extension Browser)

### 1. Setup Smart Contract (Hardhat)
Kita akan menjalankan blockchain lokal untuk simulasi.

1. Buka terminal baru, masuk ke folder contracts:
   ```bash
   cd contracts
   npm install
   ```
2. Jalankan Local Blockchain (Node):
   ```bash
   npx hardhat node
   ```
   _⚠️ Jangan tutup terminal ini! Terminal ini akan menampilkan akun tes & private key._

3. Buka terminal **BARU**, deploy contract ke network local tadi:
   ```bash
   cd contracts
   npx hardhat run scripts/deploy.js --network localhost
   ```
   👉 **Copy Address Contract** yang muncul (contoh: `0x5FbDB...`).

### 2. Setup Database (PostgreSQL)
Pastikan PostgreSQL service sudah jalan.

1. Masuk ke folder backend:
   ```bash
   cd blockchain-backend
   ```
2. Jalankan script setup (masukkan password postgres komputer anda jika diminta):
   ```bash
   ./scripts/setup_db.sh
   ```

### 3. Setup Backend (Go)
Backend perlu tahu lamat contract yang baru dideploy.

1. Set environment variable (Ganti `0xYourContractAddress` dengan yang dicopy tadi):
   ```bash
   export MERCHANT_ADDRESS="0xYourContractAddress"
   export RPC_URL="http://127.0.0.1:8545"
   # Opsional: Jika password DB bukan 'postgres'
   # export DATABASE_URL="postgres://postgres:PASSWORD@localhost:5432/blockchain_payment"
   ```
2. Jalankan server:
   ```bash
   go mod tidy
   go run cmd/api/main.go
   ```
   Backend jalan di `http://localhost:8080`.

### 4. Setup Frontend
1. Update file `blockchain-backend/frontend/payment.js`:
   ```javascript
   // Ganti baris ini dengan address contract Anda
   const MERCHANT_ADDRESS = "0xYourContractAddress";
   ```
2. Jalankan frontend:
   ```bash
   cd blockchain-backend/frontend
   python3 -m http.server 3000
   ```
3. Buka browser: `http://localhost:3000`.

---

## 🧪 Cara Test
1. Connect Wallet (Gunakan akun dari `npx hardhat node`, import Private Key ke MetaMask).
2. Klik **Pay**.
3. MetaMask akan muncul untuk konfirmasi.
4. Setelah transaksi dikirim:
   - Frontend akan update status.
   - Terminal Backend akan memunculkan log: `ERC20/Native confirmed payment sensed...`
   - Data tersimpan di PostgreSQL.
