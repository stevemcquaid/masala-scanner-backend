# Usage

`go run main.go`


# Spec
Here's an updated and complete spec for your Go backend that matches your iOS client needs.

---

## ✅ Finalized API Design

### 1. `POST /checkout`

**Description:** Submits an array of scanned items at the end of the session.

* **Request Body:** `[]Item` (array of `Item`)
* **Response:**

  ```json
  {
    "message": "Items received successfully",
    "count": 5
  }
  ```

---

### 2. `POST /info`

**Description:** Given a barcode, return information about a matching item (like name, quantity defaults, etc).
This is the backend pair of:

```swift
URL(string: "https://your-api.com/items/\(barcode)")
```

> Since that’s a `GET`, I suggest we **follow RESTful practices** and implement:

### ✅ `GET /items/{barcode}`

> Instead of `POST /info`. This allows barcode lookups to be simple and cacheable.

#### Request:

```http
GET /items/1234567890123
```

#### Response:

```json
{
  "code": "1234567890123",
  "name": "Example Item",
  "quantity": 1,
  "timestamp": "2025-08-05T18:00:00Z"
}
```

#### If barcode not found:

```http
404 Not Found
{
  "error": "Item not found"
}
```

---

## 📦 `Item` Data Model

```go
type Item struct {
    Code      string    `json:"code"`
    Name      string    `json:"name"`
    Quantity  int       `json:"quantity"`
    Timestamp time.Time `json:"timestamp"`
}
```

---

## 🗃️ Storage Strategy (for now)

* In-memory map or slice (no DB)
* Barcode lookup uses a hardcoded map like:

```go
var itemCatalog = map[string]Item{
    "1234567890123": {Code: "1234567890123", Name: "Banana", Quantity: 1, Timestamp: time.Now()},
    ...
}
```

---

## 🔐 Auth (Optional for now)

No authentication will be added unless requested.

---

## ✅ Confirm Final Scope

Please confirm the following before I generate the Go code:

1. ✅ You’re okay with `GET /items/{barcode}` instead of `POST /info`?
2. ✅ We're using in-memory storage for now (no database)?
3. ✅ You want responses to be basic JSON (not HTML/templated)?
4. ❌ No auth needed for either endpoint?

Once confirmed, I’ll provide a working Go server (Gin or net/http — your choice).
