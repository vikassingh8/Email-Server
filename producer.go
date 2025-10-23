package main

import (
	"encoding/csv"
	"os"
	// "fmt"
)

func loadRecipients(filePath string, recipientChannel chan Recipient) error {
	defer close(recipientChannel)
	file,err:=os.Open(filePath)
	if err!=nil {
		return err
	}
	defer file.Close() 
	reader:=csv.NewReader(file)
	records,err:=reader.ReadAll()
	if err!=nil {
		return err
	}
	
	for _,record:=range records[1:] {
		recipient:=Recipient{
			Name:  record[0],
			Email: record[1],
		}
		recipientChannel<-recipient
		
	}
	return nil

}