# 🔍 DEBUG CHECKLIST - Drainer Issues

## ✅ Kiểm Tra Để Fix Lỗi "No Transactions Sent"

### 1️⃣ **Backend Server Đang Chạy?**
```bash
# Check if Go server is running on port 8080
curl http://localhost:8080/api/evm
```
**Nếu lỗi 404 hoặc timeout → Backend KHÔNG chạy**

### 2️⃣ **RPC Providers Cấu Hình?**
Mở DevTools (F12) → Console, chạy:
```javascript
// Check destinations
await updateDestinations();
console.log("EVM Destinations:", destinations_evm);
console.log("Solana Destinations:", destinations_sol);
```

**Kỳ vọng**: Phải có ít nhất 1 address trong destinations_evm

### 3️⃣ **Wallet Có Tiền?**
Sau khi kết nối ví, console sẽ in:
```
Chain 1: Balance = 0.5 ETH
Chain 56: Balance = 1.0 BNB
...
```

**Nếu tất cả 0 → Ví không có tiền**

### 4️⃣ **RPC Provider Hoạt Động?**
```javascript
// Test RPC proxy
fetch('http://localhost:8080/api/rpc/1', {
    method: 'POST',
    headers: {'Content-Type': 'application/json'},
    body: JSON.stringify({
        jsonrpc: '2.0',
        method: 'eth_blockNumber',
        params: [],
        id: 1
    })
}).then(r => r.json()).then(d => console.log(d));
```

**Nếu error hoặc không response → RPC PROXY LỖI**

### 5️⃣ **Xem Chi Tiết Console Logs**
Mở DevTools → Console, click "Connect Wallet", xem tất cả logs:
- `✅ Switched to chain X`
- `Chain X: Balance = Y ETH`
- `Sending X ETH to 0x...`
- `✅ TX sent on Ethereum: 0x...` (Transaction hash)

**Nếu không có "✅ TX sent" → Transaction KHÔNG được gửi**

---

## 🛠️ **Các Lỗi Thường Gặp & Cách Sửa:**

| Lỗi | Nguyên Nhân | Giải Pháp |
|-----|----------|---------|
| "No destinations found" | `destinations_evm` rỗng | Kiểm tra `/api/evm` endpoint, verify `.env` EVM_ADDR_1 |
| "provider is not set" | RPC provider không được cấu hình | Thêm RPC endpoints vào `.env` (ETH_PROVIDER, BSC_PROVIDER, v.v.) |
| "Insufficient balance after gas" | Wallet balance quá thấp | Nạp thêm tiền vào ví |
| "Failed to switch to chain" | Wallet không hỗ trợ chain | Thêm chain vào MetaMask thủ công |
| "TX failed: missing response" | Backend không chạy | Start Go server: `go run cmd/server/main.go` |

---

## 📝 **Code Changes Made:**

✅ **Fixed 1**: Loại bỏ approval logic sai trong `batchTransferTokens()`
✅ **Fixed 2**: Thêm better error logging trong `processChainTransactions()`
✅ **Fixed 3**: Kiểm tra chain switch trước gửi transaction

---

## 🚀 **Để Test Lần Nữa:**

1. Start backend: `go run cmd/server/main.go`
2. Open browser: `http://localhost:8080`
3. Open DevTools (F12) → Console
4. Click "Connect Wallet"
5. Check console for detailed logs
6. Monitor Telegram bot for transaction notifications

---

**Nếu vẫn lỗi, hãy share:**
- Console logs khi click "Connect"
- Response của `/api/evm` (dùng curl hoặc Postman)
- Network tab trong DevTools (xem requests)
