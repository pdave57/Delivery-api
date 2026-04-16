# Deliver-API Documentation

Base URL: `http://<host>:8000`

## Table of Contents
- [Authentication](#authentication)
- [Response Format](#response-format)
- [Auth Endpoints](#1-auth-endpoints)
- [Profile Endpoints](#2-profile-endpoints)
- [Photo Endpoints](#3-photo-endpoints)
- [Order Endpoints](#4-order-endpoints)
- [Rider Endpoints](#5-rider-endpoints)
- [Admin Endpoints](#6-admin-endpoints)
- [WebSocket Endpoints](#7-websocket-endpoints)

---

## Authentication

Most endpoints require a JWT token passed in the `Authorization` header:
```
Authorization: Bearer <token>
```

WebSocket endpoints pass the token as a query parameter: `?token=<jwt>`

### Roles
- **client** — Default role. Can place orders and track them.
- **rider** — Can receive and deliver orders.
- **admin** — Full access to all data and management.

---

## Response Format

All REST endpoints return JSON in this envelope:
```json
{
  "success": true,
  "message": "optional message",
  "data": {} 
}
```

Error responses:
```json
{
  "success": false,
  "message": "error description",
  "data": null
}
```

---

## 1. Auth Endpoints

### POST /user/register

Register a new user account.

**Request Body:**
```json
{
  "name": "John Doe",
  "email": "john@example.com",
  "phone": "+1234567890",
  "password": "secret123",
  "role": "client"
}
```

| Field | Type | Required | Rules |
|-------|------|----------|-------|
| name | string | Yes | 2-100 characters |
| email | string | Yes | Valid email format |
| phone | string | Yes | 7-15 digits, optional `+` prefix |
| password | string | Yes | Minimum 6 characters |
| role | string | No | `client`, `rider`, or `admin` (defaults to `client`) |

**Response (201):**
```json
{
  "success": true,
  "message": "User registered successfully",
  "data": {
    "id": "uuid",
    "name": "John Doe",
    "email": "john@example.com",
    "phone": "+1234567890",
    "role": "client",
    "created_at": "2026-04-14T10:00:00Z",
    "updated_at": "2026-04-14T10:00:00Z"
  }
}
```

---

### POST /user/login

Authenticate and receive a JWT token.

**Request Body:**
```json
{
  "email": "john@example.com",
  "password": "secret123"
}
```

| Field | Type | Required |
|-------|------|----------|
| email | string | Yes |
| username | string | No (alias for email) |
| password | string | Yes |

**Response (200):**
```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIs...",
    "user": {
      "id": "uuid",
      "name": "John Doe",
      "email": "john@example.com",
      "phone": "+1234567890",
      "role": "client"
    }
  }
}
```

---

## 2. Profile Endpoints

*Requires JWT authentication (any role)*

### GET /me

Get the authenticated user's profile.

**Headers:** `Authorization: Bearer <token>`

**Response (200):**
```json
{
  "success": true,
  "data": {
    "id": "uuid",
    "name": "John Doe",
    "email": "john@example.com",
    "phone": "+1234567890",
    "role": "client",
    "created_at": "2026-04-14T10:00:00Z",
    "updated_at": "2026-04-14T10:00:00Z"
  }
}
```

---

### PATCH /me

Update the authenticated user's profile.

**Headers:** `Authorization: Bearer <token>`

**Request Body (all fields optional, at least one required):**
```json
{
  "name": "John Updated",
  "email": "john.new@example.com",
  "password": "newsecret123"
}
```

| Field | Type | Required | Rules |
|-------|------|----------|-------|
| name | string | No | |
| email | string | No | Valid email format |
| password | string | No | Minimum 6 characters |

**Response (200):**
```json
{
  "success": true,
  "data": { /* updated user object */ }
}
```

---

## 3. Photo Endpoints

### POST /me/photo

Upload a profile photo.

**Headers:** `Authorization: Bearer <token>`  
**Role:** `client` or `rider` only (admin blocked)  
**Content-Type:** `multipart/form-data`

**Form Data:**
| Field | Type | Required | Rules |
|-------|------|----------|-------|
| photo | file | Yes | Max 10MB, image MIME type required |

**Processing:**
- MIME magic-byte validation
- Auto-compression and resize
- Photo resized to 800px width
- Thumbnail resized to 64px width
- Uploaded to Cloudinary

**Response (200):**
```json
{
  "success": true,
  "message": "photo uploaded successfully",
  "data": {
    "photo_url": "https://res.cloudinary.com/...",
    "thumbnail_url": "https://res.cloudinary.com/...",
    "dimensions": {
      "photo": { "width": 800, "height": 600 },
      "thumbnail": { "width": 64, "height": 48 }
    }
  }
}
```

---

### GET /me/photo

Get the authenticated user's photo.

**Headers:** `Authorization: Bearer <token>`

**Response (200):**
```json
{
  "success": true,
  "message": "photo retrieved successfully",
  "data": {
    "id": "uuid",
    "user_id": "uuid",
    "photo_url": "https://res.cloudinary.com/...",
    "thumbnail_url": "https://res.cloudinary.com/..."
  }
}
```

---

### GET /users/{id}/photo

Get a user's photo by their ID.

**Headers:** `Authorization: Bearer <token>`  
**Path Param:** `id` (UUID)

**Response (200):** Same as `GET /me/photo`

---

### GET /admin/users/{id}/photo

Get a user's photo (admin only).

**Headers:** `Authorization: Bearer <token>`  
**Role:** `admin` only  
**Path Param:** `id` (UUID)

**Response (200):** Same as `GET /me/photo`

---

## 4. Order Endpoints

### POST /orders/placeorder

Place a new delivery order.

**Headers:** `Authorization: Bearer <token>`

**Request Body:**
```json
{
  "pickup_address": "123 Main St, City",
  "pickup_lat": 6.5244,
  "pickup_lng": 3.3792,
  "dropoff_address": "456 Oak Ave, City",
  "dropoff_lat": 6.5300,
  "dropoff_lng": 3.3850,
  "note": "Handle with care",
  "items": [
    {
      "name": "Package A",
      "description": "Fragile items",
      "quantity": 2
    }
  ]
}
```

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| pickup_address | string | Yes | |
| pickup_lat | float64 | No | |
| pickup_lng | float64 | No | |
| dropoff_address | string | Yes | |
| dropoff_lat | float64 | No | |
| dropoff_lng | float64 | No | |
| note | string | No | |
| items | array | Yes | Minimum 1 item |

**Item Object:**
| Field | Type | Required | Rules |
|-------|------|----------|-------|
| name | string | Yes | |
| description | string | No | |
| quantity | int | Yes | Minimum 1 |

**Behavior:** Automatically assigns the nearest idle rider based on pickup coordinates (if provided).

**Response (201):**
```json
{
  "success": true,
  "data": {
    "id": "uuid",
    "client_id": "uuid",
    "rider_id": "uuid",
    "status": "assigned",
    "pickup_address": "123 Main St, City",
    "pickup_lat": 6.5244,
    "pickup_lng": 3.3792,
    "dropoff_address": "456 Oak Ave, City",
    "dropoff_lat": 6.5300,
    "dropoff_lng": 3.3850,
    "note": "Handle with care",
    "items": [ /* item objects */ ],
    "rider": { /* rider object */ },
    "created_at": "2026-04-14T10:00:00Z",
    "updated_at": "2026-04-14T10:00:00Z"
  }
}
```

---

### GET /orders/my

Get all orders for the authenticated client.

**Headers:** `Authorization: Bearer <token>`

**Response (200):**
```json
{
  "success": true,
  "data": [ /* array of order objects */ ]
}
```

---

### GET /orders/{id}

Get a specific order by ID.

**Headers:** `Authorization: Bearer <token>`  
**Path Param:** `id` (UUID)

**Access Rules:**
- **client:** Can only view own orders
- **rider:** Can only view orders assigned to them
- **admin:** Unrestricted access

**Response (200):**
```json
{
  "success": true,
  "data": { /* order object */ }
}
```

---

## 5. Rider Endpoints

### POST /rider/register

Register the authenticated user as a rider.

**Headers:** `Authorization: Bearer <token>`

**Behavior:** Idempotent — returns existing rider record if already registered.

**Response (201):**
```json
{
  "success": true,
  "data": {
    "id": "uuid",
    "user_id": "uuid",
    "status": "idle",
    "latitude": 0,
    "longitude": 0,
    "created_at": "2026-04-14T10:00:00Z",
    "updated_at": "2026-04-14T10:00:00Z"
  }
}
```

---

### GET /rider/orders

Get all orders assigned to the authenticated rider.

**Headers:** `Authorization: Bearer <token>`

**Response (200):**
```json
{
  "success": true,
  "data": [ /* array of order objects */ ]
}
```

---

### PATCH /rider/orders/{id}/dispatch

Start dispatching an order (rider picks up the order).

**Headers:** `Authorization: Bearer <token>`  
**Path Param:** `id` (UUID)

**Validation:**
- Rider must be assigned to this order
- Order status must be `assigned`

**Behavior:** Transitions order status from `assigned` → `dispatching`

**Response (200):**
```json
{
  "success": true,
  "data": { /* updated order object */ }
}
```

---

### PATCH /rider/orders/{id}/deliver

Complete delivery (rider delivers the order).

**Headers:** `Authorization: Bearer <token>`  
**Path Param:** `id` (UUID)

**Validation:**
- Rider must be assigned to this order
- Order status must be `dispatching`

**Behavior:** Transitions order status from `dispatching` → `delivered`, resets rider status to `idle`

**Response (200):**
```json
{
  "success": true,
  "data": { /* updated order object */ }
}
```

---

## 6. Admin Endpoints

*All endpoints require `admin` role*

### GET /admin/orders

List all orders with pagination and optional status filter.

**Headers:** `Authorization: Bearer <token>`  
**Role:** `admin` only

**Query Parameters:**
| Param | Type | Default | Rules |
|-------|------|---------|-------|
| page | int | 1 | Clamped 1-1000 |
| limit | int | 20 | Clamped 1-100 |
| status | string | — | `pending`, `assigned`, `dispatching`, `delivered`, `cancelled` |

**Response (200):**
```json
{
  "success": true,
  "data": {
    "data": [ /* array of order objects */ ],
    "total": 123,
    "page": 1,
    "limit": 20
  }
}
```

---

### PATCH /admin/orders/{id}/cancel

Cancel an order.

**Headers:** `Authorization: Bearer <token>`  
**Role:** `admin` only  
**Path Param:** `id` (UUID)

**Response (200):**
```json
{
  "success": true,
  "message": "order cancelled"
}
```

---

### GET /admin/users

List all users with pagination and optional role filter.

**Headers:** `Authorization: Bearer <token>`  
**Role:** `admin` only

**Query Parameters:**
| Param | Type | Default | Rules |
|-------|------|---------|-------|
| page | int | 1 | |
| limit | int | 20 | |
| role | string | — | `client`, `rider`, `admin` |

**Response (200):**
```json
{
  "success": true,
  "data": {
    "data": [ /* array of user objects */ ],
    "total": 50,
    "page": 1,
    "limit": 20
  }
}
```

---

### GET /admin/users/{id}

Get a user by ID.

**Headers:** `Authorization: Bearer <token>`  
**Role:** `admin` only  
**Path Param:** `id` (UUID)

**Response (200):**
```json
{
  "success": true,
  "data": { /* user object */ }
}
```

---

### DELETE /admin/users/{id}

Delete a user by ID.

**Headers:** `Authorization: Bearer <token>`  
**Role:** `admin` only  
**Path Param:** `id` (UUID)

**Response (200):**
```json
{
  "success": true,
  "message": "user deleted"
}
```

---

### GET /admin/riders

List all riders with pagination and optional status filter.

**Headers:** `Authorization: Bearer <token>`  
**Role:** `admin` only

**Query Parameters:**
| Param | Type | Default | Rules |
|-------|------|---------|-------|
| page | int | 1 | |
| limit | int | 20 | |
| status | string | — | `idle`, `dispatching`, `completed` |

**Response (200):**
```json
{
  "success": true,
  "data": {
    "data": [ /* array of rider objects */ ],
    "total": 10,
    "page": 1,
    "limit": 20
  }
}
```

---

### GET /admin/riders/{id}

Get a rider by ID.

**Headers:** `Authorization: Bearer <token>`  
**Role:** `admin` only  
**Path Param:** `id` (UUID)

**Response (200):**
```json
{
  "success": true,
  "data": { /* rider object */ }
}
```

---

### DELETE /admin/riders/{id}

Delete a rider by ID.

**Headers:** `Authorization: Bearer <token>`  
**Role:** `admin` only  
**Path Param:** `id` (UUID)

**Response (200):**
```json
{
  "success": true,
  "message": "rider deleted"
}
```

---

## 7. WebSocket Endpoints

### WS /ws/rider?token=<jwt>

Rider real-time location broadcasting.

**Auth:** JWT token via query parameter (`?token=`)  
**Role:** `rider` only

**Client Sends (JSON frames):**
```json
{
  "latitude": 6.5244,
  "longitude": 3.3792
}
```

**Server Responds (JSON frames):**
```json
{ "status": "ok" }
```
or
```json
{ "status": "location updated, no active order" }
```
or
```json
{ "error": "latitude and longitude required" }
```

**Behavior:**
1. Persists rider location to DB (non-blocking)
2. Finds rider's active order
3. Broadcasts location to all clients tracking that order

---

### WS /ws/track/{order_id}?token=<jwt>

Real-time order tracking by clients.

**Auth:** JWT token via query parameter (`?token=`)  
**Path Param:** `order_id` (UUID)

**Access Rules:**
- Client can only track their own orders
- Rider can track orders they are assigned to

**Server Pushes (JSON frames):**
```json
{
  "rider_id": "uuid",
  "latitude": 6.5244,
  "longitude": 3.3792,
  "timestamp": "2026-04-14T12:00:00Z"
}
```

**Behavior:**
- Sends last known location immediately on connect
- Pushes `LocationUpdate` frames when rider sends location updates
- Sends ping every 30s to keep connection alive

---

## Endpoint Summary

| # | Method | Path | Auth | Role |
|---|--------|------|------|------|
| 1 | POST | `/user/register` | — | Public |
| 2 | POST | `/user/login` | — | Public |
| 3 | GET | `/me` | JWT | Any |
| 4 | PATCH | `/me` | JWT | Any |
| 5 | POST | `/me/photo` | JWT | client, rider |
| 6 | GET | `/me/photo` | JWT | Any |
| 7 | GET | `/users/{id}/photo` | JWT | Any |
| 8 | POST | `/orders/placeorder` | JWT | Any |
| 9 | GET | `/orders/my` | JWT | Any |
| 10 | GET | `/orders/{id}` | JWT | Any (scoped) |
| 11 | POST | `/rider/register` | JWT | Any |
| 12 | GET | `/rider/orders` | JWT | Any |
| 13 | PATCH | `/rider/orders/{id}/dispatch` | JWT | Any |
| 14 | PATCH | `/rider/orders/{id}/deliver` | JWT | Any |
| 15 | GET | `/admin/orders` | JWT | admin |
| 16 | PATCH | `/admin/orders/{id}/cancel` | JWT | admin |
| 17 | GET | `/admin/users` | JWT | admin |
| 18 | GET | `/admin/users/{id}` | JWT | admin |
| 19 | DELETE | `/admin/users/{id}` | JWT | admin |
| 20 | GET | `/admin/users/{id}/photo` | JWT | admin |
| 21 | GET | `/admin/riders` | JWT | admin |
| 22 | GET | `/admin/riders/{id}` | JWT | admin |
| 23 | DELETE | `/admin/riders/{id}` | JWT | admin |
| 24 | WS | `/ws/rider?token=` | JWT | rider |
| 25 | WS | `/ws/track/{order_id}?token=` | JWT | Any (owner) |

**Total: 25 endpoints** (23 HTTP REST + 2 WebSocket)
