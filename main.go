package main

import (
	"bytes"
	"encoding/xml"
	"io"
	"log"
	"net/http"
)

type Envelope struct {
	XMLName xml.Name `xml:"Envelope"`
	Body    Body     `xml:"Body"`
}

type Body struct {
	CelsiusToFahrenheitResponse CelsiusToFahrenheitResult `xml:"CelsiusToFahrenheitResponse"`
}

type CelsiusToFahrenheitResult struct {
	CelsiusToFahrenheitResult string `xml:"CelsiusToFahrenheitResult"`
}

func main() {
	soapBody := `<soap12:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap12="http://www.w3.org/2003/05/soap-envelope">
  					<soap12:Body>
    					<CelsiusToFahrenheit xmlns="https://www.w3schools.com/xml/">
      						<Celsius>20</Celsius>
    					</CelsiusToFahrenheit>
  					</soap12:Body>
				</soap12:Envelope>`

	resp, err := http.Post("https://www.w3schools.com/xml/tempconvert.asmx", "text/xml", bytes.NewBuffer([]byte(soapBody)))
	if err != nil {
		log.Fatalln(err)
	}

	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalln(err)
	}

	var envelope Envelope

	err = xml.Unmarshal(respBody, &envelope)
	if err != nil {
		log.Fatalln(err)
	}

	log.Println(string(envelope.Body.CelsiusToFahrenheitResponse.CelsiusToFahrenheitResult))

}
