# Country Info API

A simple Go web application that provides country information through two REST endpoints.

## Features

- Built with Go's chi router
- Uses zerolog for structured logging
- Case-insensitive matching for both endpoints
- Thread-safe data access with sync.RWMutex

## Endpoints

### GET /api/list/country
Returns a list of countries based on partial name matching.

**Query Parameters:**
- `query` (optional): Partial country name for filtering

**Examples:**
```bash
# Get all countries
curl http://localhost:8080/api/list/country

# Get countries containing "united"
curl http://localhost:8080/api/list/country?query=united
```

### GET /api/info/country
Returns detailed information about a specific country.

**Query Parameters:**
- `query` (required): Exact country name

**Examples:**
```bash
# Get info for United States
curl http://localhost:8080/api/info/country?query=united%20states

# Case-insensitive matching
curl http://localhost:8080/api/info/country?query=UNITED%20STATES
```

## Response Format

### Country List Response
```json
[
  {
    "country_name": "united states"
  },
  {
    "country_name": "united kingdom"
  }
]
```

### Country Info Response
```json
{
  "capital_city_name": "Washington D.C.",
  "money_unit": "USD",
  "population": 331900000
}
```

## Running the Application

```bash
# Build the application
go build -o country-info main.go

# Run the application
./country-info

# Or run directly with go
go run main.go
```

The server will start on port 8080.

## Available Countries

The application includes dummy data for 16 countries:
- United States, Canada, United Kingdom, Germany, France
- Japan, Australia, Brazil, India, China
- Italy, Spain, Mexico, South Korea, Russia

## Error Responses

- `400 Bad Request`: Missing required query parameter
- `404 Not Found`: Country not found