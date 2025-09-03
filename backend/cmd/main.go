package cmd

func main(){
	filePath := "./document.pdf"
	
	// Check if the file exists for this example
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		fmt.Printf("Error: File not found at %s. Please create a dummy file to test.\n", filePath)
		return
	}

	extractedText, err := ExtractText(filePath)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Println("Extracted Text:")
	fmt.Println("---------------")
	fmt.Println(extractedText)
}