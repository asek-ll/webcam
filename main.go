package main

import (
	"fmt"
	"log"
	"net/http"
	"os/exec"
)

func main() {
	http.HandleFunc("/", handleRoot)
	http.HandleFunc("/image", handleImage)

	fmt.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func handleRoot(w http.ResponseWriter, r *http.Request) {
	html := `
<!DOCTYPE html>
<html>
<head>
    <title>Webcam Stream</title>
</head>
<body>
    <h1>Current Webcam Image</h1>
    <img id="webcam" src="/webcam/image" alt="Webcam Image" style="max-width: 100%; height: auto;">
    <script>
        setInterval(function() {
            document.getElementById('webcam').src = '/webcam/image?t=' + new Date().getTime();
        }, 10000);
    </script>
</body>
</html>
`
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprint(w, html)
}

func handleImage(w http.ResponseWriter, r *http.Request) {
	// Capture image from webcam using ffmpeg
	cmd := exec.Command("ffmpeg", "-f", "video4linux2", "-i", "/dev/video0",
		"-vframes", "1", "-f", "mjpeg", "pipe:1")

	out, err := cmd.Output()
	if err != nil {
		http.Error(w, "Failed to capture image", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "image/jpeg")
	w.Write(out)
}
