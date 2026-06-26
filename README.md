# ASCII Art Web

A web-based ASCII art generator built with **Go (Golang)**. This project converts user input into stylized ASCII text using selected font templates. It includes input validation, character limit enforcement, and a responsive web interface.

---

## 📄 Description

This project provides a user-friendly web interface to convert plain text into ASCII art. The application supports multiple banner styles and validates input to ensure it consists only of printable ASCII characters.

---

## 👥 Authors

- [aalsaffar](https://learn.reboot01.com/git/aalsaffar)
- [aliabdulla5](https://learn.reboot01.com/git/aliabdulla5)

---

## 🚀 Usage: How to Run

1. **Clone the Repository**

   ```bash
   git clone https://github.com/alihussainalsaffar/ascii-art-web.git
   cd ascii-art-web/

---

2. **Run the Server**
   
   ```bash
   cd backend/cmd/
   go run main.go

---

3. **Access the App**

   Open your browser at http://localhost:8080

---

## 🔍 Implementation Details: Algorithm

The ASCII Art Web application follows a modular and structured algorithmic flow to process user input and render it as ASCII art. Here's how it works:

1. **Input Handling**  
   - The user submits text input via an HTML form.
   - The backend receives this input via a POST request.

2. **Validation**  
   - the input is validated using the `IsAscii()` function:
     ```go
     func IsAscii(s string) bool {
         for _, v := range s {
             if v < 32 || v > 126 {
                 return false
             }
         }
         return true
     }
     ```
   - This ensures that only **printable ASCII characters** are processed.

3. **Font File Parsing**  
   - Based on the user's banner selection (`standard.txt`, `shadow.txt`, or `thinkertoy.txt`), the appropriate file is read.
   - These files store stylized versions of printable characters in **8-line blocks** per character.
   - Each character's ASCII code is used to calculate its offset in the font file.

4. **Art Construction**  
   - For each line (1 to 8), the program iterates over every character in the input.
   - It appends the corresponding line from each character’s 8-line representation, building the ASCII art line by line.

5. **Response Rendering**  
   - The fully constructed ASCII art is then returned to the frontend for display.

6. **Error Handling**  
   - If input validation fails (non-ASCII), the app displays a custom error message.