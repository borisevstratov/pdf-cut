# pdf-cut

A tiny, fast, and straightforward REST API for working with PDF files. No complex SDKs. Just pure HTTP.

![GitHub License](https://img.shields.io/github/license/borisevstratov/pdf-cut)
![GitHub Downloads (all assets, all releases)](https://img.shields.io/github/downloads/borisevstratov/pdf-cut/total)
![GitHub Actions Workflow Status](https://img.shields.io/github/actions/workflow/status/borisevstratov/pdf-cut/build)

---

## Usage

### Run the container with Docker

```bash
docker run -p 8080:8080 ghcr.io/borisevstratov/pdf-cut:latest
```

The API will be available at: http://localhost:8080

### Run with Docker Compose

```yaml
services:
  pdf-cut:
    image: ghcr.io/borisevstratov/pdf-cut:latest
    container_name: pdf-cut
    ports:
      - "8080:8080"
```

Start with:

```bash
docker compose up -d
```

## API

### Health

**GET** `/health`  — Health check.

---

### Compress PDF

**POST** `/compress` — Reduces the size of a PDF file.  

**Payload:**  

- `file` (multipart/form-data, optional): PDF file  
- `url` (form-data, optional): Public link to a remote PDF  

**Response:** compressed PDF file  

---

### Extract Pages

**POST** `/extract` — Extracts a range of pages from a PDF.  

**Payload:**  

- `file` (multipart/form-data, optional): PDF file  
- `url` (form-data, optional): Public link to a remote PDF  
- `pageStart` (integer, required): first page to include  
- `pageEnd` (integer, required): last page to include  

**Response:** a new PDF containing only the selected pages  

---

### Merge PDFs

**POST** `/merge` — Combines multiple PDFs into a single document.  

**Payload:**  

- `files` (multipart/form-data, optional): Multiple PDF files  
- `urls` (form-data, optional): JSON array of public links to PDFs  

  ```json
  ["https://example.com/a.pdf", "https://example.com/b.pdf"]
  ```

## Local development

Running locally:

```bash
go run main.go
go build -o pdf-cut .
```

Build with Docker:

```bash
docker build -t pdf-cut .
docker run -p 8080:8080 pdf-cut
```
