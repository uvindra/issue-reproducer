# env-variable-reader

A Go HTTP REST service that reads environment variables and returns their values as JSON.

## Features

- Single GET endpoint: `/vars`
- Query parameter: `name` (can be repeated for multiple variables)
- Returns JSON response with variable names and their values

## Usage

### Building

```bash
go build -o env-variable-reader .
```

### Running

```bash
./env-variable-reader
```

By default, the service runs on port 9090.

```bash
./env-variable-reader
```

### API

**Endpoint:** `GET /vars`

**Query Parameters:**
- `name` - Name of the environment variable to read (can be repeated)

**Response Format:**
```json
{
  "variables": [ 
            {
                "name": "HOME",
                "value": "/home/dev"
            },
            {
                "name": "USER",
                "value": "dev"
            },
        ]
}
```

### Examples

Read a single environment variable:
```bash
curl "http://localhost:9090/vars?name=HOME"
```

Read multiple environment variables:
```bash
curl "http://localhost:9090/vars?name=HOME&name=USER&name=PATH"
```

## Testing

Run the tests with:
```bash
go test -v
```
