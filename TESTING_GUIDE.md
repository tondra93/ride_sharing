# Testing Guide - Pathao Mini Ride Sharing API

## Prerequisites
- Thunder Client extension installed in VS Code
- PostgreSQL running locally
- API server running on port 8080

## Step 1: Import Thunder Client Collection

1. Open VS Code
2. Click on the Thunder Client icon in the sidebar (lightning bolt icon)
3. Click on "Collections" tab
4. Click the three dots menu (⋮) → "Import"
5. Select the file: `thunder-collection.json` from your project root
6. The collection "Ride Sharing API - Pathao Mini" will be imported with all endpoints

## Step 2: Testing Flow (Complete Ride Lifecycle)

### A. Register Users

**1. Register a Rider:**
- Open: `Authentication` → `Register Rider`
- Click "Send"
- You'll get a response with a token
- **Copy the token** from the response

**2. Register a Driver:**
- Open: `Authentication` → `Register Driver`
- Click "Send"
- You'll get a response with a token
- **Copy this token too** (keep both tokens in a notepad)

### B. Test Rider Flow

**3. Login as Rider:**
- Open: `Authentication` → `Login Rider`
- Click "Send"
- Copy the `token` from response

**4. Update Authorization:**
- For all requests in "Rides (Rider)" folder
- Replace `Bearer YOUR_RIDER_TOKEN_HERE` with `Bearer <your-actual-token>`

**5. Create a Ride:**
- Open: `Rides (Rider)` → `Create Ride Request`
- Make sure Authorization header has your rider token
- Click "Send"
- Note the `ride.id` from the response (e.g., 1)

**6. View Your Rides:**
- Open: `Rides (Rider)` → `Get All Rides`
- Click "Send"
- You should see the ride you just created

### C. Test Driver Flow

**7. Login as Driver:**
- Open: `Authentication` → `Login Driver`
- Click "Send"
- Copy the `token` from response

**8. Update Driver Authorization:**
- For all requests in "Driver Operations" folder
- Replace `Bearer YOUR_DRIVER_TOKEN_HERE` with `Bearer <your-driver-token>`

**9. Toggle Driver Availability (Go Online):**
- Open: `Driver Operations` → `Toggle Driver Availability`
- Click "Send"
- You should see `"is_available": true`

**10. View Available Rides:**
- Open: `Driver Operations` → `Get Available Rides`
- Click "Send"
- You should see the ride created by the rider

**11. Accept a Ride:**
- Open: `Driver Operations` → `Accept Ride`
- Update the URL: Change `/rides/1/accept` to match your ride ID
- Click "Send"
- Ride status should change to "accepted"

**12. Start the Ride:**
- Open: `Driver Operations` → `Start Ride`
- Update the URL: Change `/rides/1/start` to match your ride ID
- Click "Send"
- Ride status should change to "started"

**13. Complete the Ride:**
- Open: `Driver Operations` → `Complete Ride`
- Update the URL: Change `/rides/1/complete` to match your ride ID
- Click "Send"
- Ride status should change to "completed"

**14. Check Driver Stats:**
- Open: `Driver Operations` → `Get Driver Stats`
- Click "Send"
- You should see total_rides: 1, earnings, ratings, etc.

### D. Test Rating System

**15. Rate the Driver (as Rider):**
- Switch back to Rider token in Authorization header
- Open: `Rides (Rider)` → `Rate Ride`
- Update the URL: Change `/rides/1/rate` to match your ride ID
- Change rating in body (1-5)
- Click "Send"

**16. Rate the Rider (as Driver):**
- Switch to Driver token in Authorization header
- Open the same `Rate Ride` endpoint
- Click "Send"

## Step 3: Manual Testing with Thunder Client (Without Collection)

If you prefer to create requests manually:

### Example: Register Rider
1. Click "New Request" in Thunder Client
2. Set method to `POST`
3. URL: `http://localhost:8080/api/auth/register`
4. Go to "Body" tab → Select "JSON"
5. Paste:
```json
{
  "name": "John Doe",
  "email": "john@example.com",
  "password": "password123",
  "phone": "01712345678",
  "role": "rider"
}
```
6. Click "Send"

### Example: Login
1. New Request → `POST`
2. URL: `http://localhost:8080/api/auth/login`
3. Body (JSON):
```json
{
  "email": "john@example.com",
  "password": "password123"
}
```
4. Click "Send"
5. Copy the token from response

### Example: Create Ride (Protected Route)
1. New Request → `POST`
2. URL: `http://localhost:8080/api/rides`
3. Go to "Headers" tab
4. Add header:
   - Name: `Authorization`
   - Value: `Bearer <paste-your-token-here>`
5. Go to "Body" tab → JSON
6. Paste:
```json
{
  "pickup_location": "Mirpur 10, Dhaka",
  "pickup_lat": 23.8103,
  "pickup_lng": 90.4125,
  "dropoff_location": "Dhanmondi 27, Dhaka",
  "dropoff_lat": 23.7465,
  "dropoff_lng": 90.3763
}
```
7. Click "Send"

## Quick Reference: All Endpoints

### Authentication (Public)
- `POST /api/auth/register` - Register
- `POST /api/auth/login` - Login

### Authentication (Protected)
- `GET /api/auth/profile` - Get profile
- `PUT /api/auth/profile` - Update profile

### Rides (Rider - Protected)
- `POST /api/rides` - Create ride
- `GET /api/rides` - List rides
- `GET /api/rides/:id` - Get ride details
- `DELETE /api/rides/:id` - Cancel ride
- `POST /api/rides/:id/rate` - Rate ride

### Driver Operations (Driver Only - Protected)
- `GET /api/driver/available-rides` - View available rides
- `POST /api/driver/toggle-availability` - Go online/offline
- `POST /api/driver/rides/:id/accept` - Accept ride
- `POST /api/driver/rides/:id/start` - Start ride
- `POST /api/driver/rides/:id/complete` - Complete ride
- `GET /api/driver/stats` - View stats

## Tips

1. **Save your tokens**: Keep rider and driver tokens in a text file for easy access
2. **Use Environment Variables**: In Thunder Client, you can create environment variables for tokens
3. **Check server logs**: Watch the terminal where `go run main.go` is running to see request logs
4. **Database**: You can connect to PostgreSQL to see the data being created

## Troubleshooting

**401 Unauthorized Error:**
- Check if token is included in Authorization header
- Ensure format is: `Bearer <token>` (with space after Bearer)
- Token might be expired (24 hours validity)

**403 Forbidden Error:**
- You're using wrong role (e.g., rider trying to access driver endpoint)
- Login with correct role

**404 Not Found:**
- Check the ride ID in the URL
- Ensure the resource exists

**500 Internal Server Error:**
- Check if PostgreSQL is running
- Check server logs for detailed error message

## Database Check

To verify data in PostgreSQL:
```sql
-- Connect to database
psql -U postgres -d ride_sharing

-- View users
SELECT id, name, email, role, is_available FROM users;

-- View rides
SELECT id, rider_id, driver_id, status, fare, pickup_location, dropoff_location FROM rides;
```

Happy Testing! 🚀
