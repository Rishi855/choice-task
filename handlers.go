package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

func UploadExcel(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file uploaded"})
		return
	}

	openedFile, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to open file"})
		return
	}
	defer openedFile.Close()

	fileByte, err := io.ReadAll(openedFile)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read file"})
		return
	}

	jobID := uuid.New().String()

	jobData := map[string]string{
		"status": "PROCESSING",
		"error":  "",
	}

	jobJson, _ := json.Marshal(jobData)
	RedisClient.Set(Ctx, fmt.Sprintf("job:%s", jobID), jobJson, 24*time.Hour)

	go ProcessExcelAsync(jobID, fileByte)

	c.JSON(http.StatusAccepted, gin.H{"message": "Excel processing started", "job_id": jobID})
}

func GetJobStatus(c *gin.Context) {
	jobID := c.Param("job_id")

	val, err := RedisClient.Get(Ctx, fmt.Sprintf("job:%s", jobID)).Result()
	if err == redis.Nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Job not found"})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to query status"})
		return
	}

	var status map[string]string
	_ = json.Unmarshal([]byte(val), &status)
	c.JSON(http.StatusOK, status)
}

func GetContacts(c *gin.Context) {
	cached, err := RedisClient.HGetAll(Ctx, "contacts:all").Result()
	if err == nil && len(cached) > 0 {
		contacts := make([]Contact, 0, len(cached))
		for _, v := range cached {
			var contact Contact
			if err := json.Unmarshal([]byte(v), &contact); err == nil {
				contacts = append(contacts, contact)
			}
		}
		c.JSON(http.StatusOK, gin.H{
			"source":   "cache",
			"contacts": contacts,
		})
		return
	}

	var contacts []Contact
	if err := DB.Find(&contacts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	cacheFields := make(map[string]interface{}, len(contacts))
	for _, contact := range contacts {
		if contactJSON, err := json.Marshal(contact); err == nil {
			cacheFields[contact.Email] = contactJSON
		}
	}
	if len(cacheFields) > 0 {
		RedisClient.HSet(Ctx, "contacts:all", cacheFields)
		RedisClient.Expire(Ctx, "contacts:all", 5*time.Minute)
	}
	c.JSON(http.StatusOK, gin.H{
		"source":   "database",
		"contacts": contacts,
	})
}

func UpdateContact(c *gin.Context) {
	id := c.Param("id")
	var contact Contact
	if err := DB.First(&contact, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Contact not found"})
		return
	}

	var input UpdateContactInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.FirstName != nil {
		contact.FirstName = *input.FirstName
	}
	if input.LastName != nil {
		contact.LastName = *input.LastName
	}
	if input.CompanyName != nil {
		contact.CompanyName = *input.CompanyName
	}
	if input.Address != nil {
		contact.Address = *input.Address
	}
	if input.City != nil {
		contact.City = *input.City
	}
	if input.County != nil {
		contact.County = *input.County
	}
	if input.Postal != nil {
		contact.Postal = *input.Postal
	}
	if input.Phone != nil {
		contact.Phone = *input.Phone
	}
	if input.Email != nil {
		contact.Email = *input.Email
	}
	if input.Web != nil {
		contact.Web = *input.Web
	}

	if err := DB.Save(&contact).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update record"})
		return
	}

	if contactJSON, err := json.Marshal(contact); err == nil {
		RedisClient.HSet(Ctx, "contacts:all", contact.Email, contactJSON)
		RedisClient.Expire(Ctx, "contacts:all", 5*time.Minute)
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "contact updated successfully",
		"contact": contact,
	})
}

func DeleteContact(c *gin.Context) {
	id := c.Param("id")
	var contact Contact
	if err := DB.First(&contact, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Contact not found"})
		return
	}

	if err := DB.Delete(&contact).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete contact"})
		return
	}

	RedisClient.HDel(Ctx, "contacts:all", contact.Email)
	c.JSON(http.StatusOK, gin.H{"message": "Contact deleted successfully"})
}