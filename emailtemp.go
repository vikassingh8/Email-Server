package main
import (
	"bytes"
	"text/template"
)


func executeTemplate(recipient Recipient) (string, error) {
	// Load and parse the email template file
	tmpl, err := template.ParseFiles("email.templ")
	if err != nil {
		return "", err
	}

	// Execute the template with the recipient data
	var buf bytes.Buffer
	err = tmpl.Execute(&buf, recipient)
	if err != nil {
		return "", err
	}

	return buf.String(), nil
}