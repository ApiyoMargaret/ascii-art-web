# Ascii-Art-Web

## Description
Ascii-Art-Web is a web-based interface for the Ascii-Art project. It provides a Graphical User Interface (GUI) that allows users to input text and choose between different banner styles (Standard, Shadow, and Thinkertoy) to generate stylized ASCII art. The project focuses on handling HTTP requests, serving HTML templates, and managing server-side logic using Go's standard library.

## Authors

- [Teddy Odhiambo](https://learn.zone01kisumu.ke/git/tedodhiambo)
- [Bramwel Mutugi](https://learn.zone01kisumu.ke/git/mumutugi)
- [Margaret Apiyo](https://learn.zone01kisumu.ke/git/margaapiyo)

## Usage: How to run
To run the server locally, ensure you have Go installed and follow these steps:

1. **Clone the repository:**
   ```bash
   git clone https://learn.zone01kisumu.ke/git/mumutugi/ascii-art-web.git
   ```
2. **Navigate to the root directory:**
   ```bash
   cd ascii-art-web
   ```
3. **Run the server:**
   ```bash
   go run main.go
   ```
4. **Access the GUI:**
   Open your web browser and go to `http://localhost:8080` (or your specified port).

## Implementation Details: Algorithm
The project is built using the following logic:

1.  **Server Setup:** A Go HTTP server is initialized using the `net/http` package, listening for requests on a defined port.
2.  **Routing:**
    - `GET /`: The server executes the `index.html` template located in the `templates/` directory and serves the main page.
    - `POST /ascii-art`: The server retrieves the user's text and selected banner from the form data.
3.  **ASCII Generation:**
    - The server validates the input and checks for the existence of the requested banner file.
    - It maps the input text to the corresponding character representations within the banner file.
    - Newline characters are handled to ensure proper multi-line formatting.
4.  **Error Handling:**
    - **200 OK**: Returned for successful requests.
    - **400 Bad Request**: Returned if the user sends an invalid request or malformed data.
    - **404 Not Found**: Returned if a template or banner file is missing.
    - **500 Internal Server Error**: Returned for unexpected server-side failures (e.g., file reading errors).
5.  **Output:** The resulting ASCII string is passed back to the template and displayed on the webpage within a `<pre>` tag to preserve formatting.

## Instructions
- The server is written entirely in **Go**.
- Uses only **Standard Go Packages**.
- HTML templates are located in the `templates/` directory.
- Respects clean coding practices and modular design.
