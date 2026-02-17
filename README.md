# portnote

Track service ports and notes from the command line.

## Screenshot

![Portnote Screenshot](./screenshot.png)

## Features

- Add a note for a port
- List all saved entries
- Search by note text or port number
- Delete entries by port
- Choose a custom data file path with a flag

## Installation

### Build locally

```bash
git clone https://github.com/sottey/portnote
cd portnote
go build -o portnote .
```

### Optional: make it available globally

```bash
mv ./portnote /usr/local/bin/portnote
```

## Usage

```bash
portnote [flags] [command]
```

### Global flags

- `-f, --file string`: path to data file  
  Default: `~/.portnotes.json`

### Commands

#### Add

```bash
portnote add <port> <note...>
```

Example:

```bash
portnote add 8000 Homepage dashboard
```

#### List

```bash
portnote list
```

Example output:

```text
8000 Homepage dashboard
8080 API gateway
```

#### Search

```bash
portnote search <query>
```

Search matches:
- Port number text (for example `8000`)
- Note text (case-insensitive, for example `dash`)

Examples:

```bash
portnote search dash
portnote search 8000
```

#### Delete

```bash
portnote delete <port>
```

Example:

```bash
portnote delete 8000
```

## Data storage

Entries are stored as JSON in the configured file path.

Default file:

```text
~/.portnotes.json
```

Example data format:

```json
[
  {
    "port": 8000,
    "note": "Homepage dashboard"
  },
  {
    "port": 8080,
    "note": "API gateway"
  }
]
```

## Example workflow

```bash
portnote add 8000 Homepage dashboard
portnote add 8080 API gateway
portnote list
portnote search dash
portnote search 8080
portnote delete 8000
portnote list
```

## Error behavior

- Adding an existing port returns an error
- Deleting a missing port returns an error
- Ports must be between `1` and `65535`
- Empty notes and empty search queries are rejected

## Development

```bash
go run . --help
```

Use a custom data file while testing:

```bash
go run . --file /tmp/portnotes.json add 8000 Homepage dashboard
go run . --file /tmp/portnotes.json list
```
