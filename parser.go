package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

func ProcessExcelAsync(jobId string, fileByte []byte) {
	ctx := context.Background()

	updateJobStatus := func(status, errMsg string) {
		jsonData := map[string]string{
			"status": status,
			"error":  errMsg,
		}
		jobJson, _ := json.Marshal(jsonData)
		RedisClient.Set(ctx, fmt.Sprintf("job:%s", jobId), jobJson, 24*time.Hour)
	}

	reader := bytes.NewReader(fileByte)
	f, err := excelize.OpenReader(reader)
	if err != nil {
		updateJobStatus("FAILED", fmt.Sprintf("Failed to open Excel file: %v", err))
		return
	}
	defer f.Close()

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		updateJobStatus("FAILED", "No sheets found in Excel file")
		return
	}
	sheetName := sheets[0]

	rows, err := f.GetRows(sheetName)
	if err != nil {
		updateJobStatus("FAILED", fmt.Sprintf("Failed to get rows: %v", err))
		return
	}

	if len(rows) < 2 {
		updateJobStatus("FAILED", "No data rows found in Excel file")
		return
	}

	headers := rows[0]
	if len(headers) < 10 {
		updateJobStatus("FAILED", "Excel must contain at least 10 columns (first_name, last_name, company_name, address, city, county, postal, phone, email, web)")
		return
	}

	for i := range headers {
		headers[i] = strings.TrimSpace(strings.ToLower(headers[i]))
	}

	if headers[0] != "first_name" || headers[1] != "last_name" ||
		(headers[2] != "company_" && headers[2] != "company_name") ||
		headers[3] != "address" || headers[4] != "city" ||
		headers[5] != "county" || headers[6] != "postal" ||
		headers[7] != "phone" || headers[8] != "email" || headers[9] != "web" {
		updateJobStatus("FAILED", "Invalid column headers. Expected: first_name, last_name, company_name, address, city, county, postal, phone, email, web")
		return
	}

	var contacts []Contact

	for i := 1; i < len(rows); i++ {
		row := rows[i]
		if len(row) < 10 {
			continue
		}

		firstName := row[0]
		lastName := row[1]
		companyName := row[2]
		address := row[3]
		city := row[4]
		county := row[5]
		postal := row[6]
		phone := row[7]
		email := row[8]
		web := row[9]

		if firstName == "" || lastName == "" || email == "" {
			updateJobStatus("FAILED", fmt.Sprintf("Row %d: first_name, last_name, and email cannot be empty", i+1))
			return
		}

		contacts = append(contacts, Contact{
			FirstName:   firstName,
			LastName:    lastName,
			CompanyName: companyName,
			Address:     address,
			City:        city,
			County:      county,
			Postal:      postal,
			Phone:       phone,
			Email:       email,
			Web:         web,
		})
	}

	tx := DB.Begin()
	for i := range contacts {
		c := &contacts[i]
		err := tx.Where(Contact{Email: c.Email}).
			Assign(Contact{
				FirstName:   c.FirstName,
				LastName:    c.LastName,
				CompanyName: c.CompanyName,
				Address:     c.Address,
				City:        c.City,
				County:      c.County,
				Postal:      c.Postal,
				Phone:       c.Phone,
				Web:         c.Web,
				UpdatedAt:   time.Now(),
			}).FirstOrCreate(c).Error

		if err != nil {
			tx.Rollback()
			updateJobStatus("FAILED", fmt.Sprintf("Failed to create contact: %v", err))
			return
		}
	}

	if err := tx.Commit().Error; err != nil {
		updateJobStatus("FAILED", fmt.Sprintf("Failed to commit transaction: %v", err))
		return
	}

	cacheFields := make(map[string]interface{}, len(contacts))
	for _, c := range contacts {
		if contactJson, err := json.Marshal(c); err == nil {
			cacheFields[c.Email] = contactJson
		}
	}
	if len(cacheFields) > 0 {
		RedisClient.HSet(ctx, "contacts:all", cacheFields)
		RedisClient.Expire(ctx, "contacts:all", 5*time.Minute)
	}

	updateJobStatus("SUCCESS", "")
	log.Printf("Import Job %s finished. Imported %d items.", jobId, len(contacts))
}