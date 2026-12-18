package controller

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/scientist-v08/bphs/dto"
	"github.com/scientist-v08/bphs/services/dob"
	"github.com/scientist-v08/bphs/services/geoapify"
)

func DobForAll(c *gin.Context) {
	// 1. Obtain the request body from the post request and validate them.
	var req dto.BirthChartReq

	// 2. Validate request body
	if err := c.ShouldBindJSON(&req); err != nil {
		// err will be validator.ValidationErrors if validation failed
		var errs []string

		if validationErrs, ok := err.(validator.ValidationErrors); ok {
			for _, e := range validationErrs {
				// You can customize messages here
				switch e.Tag() {
				case "raashi":
					errs = append(errs, e.Field()+" must be a valid rāśi")
				default:
					errs = append(errs, e.Error())
				}
			}
		} else {
			errs = append(errs, err.Error())
		}

		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "validation failed",
			"details": errs,
		})
		return
	}

	// 3. Calculate the results
	res, err := dob.Calculate(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	// 4. Send back the results
	c.JSON(http.StatusOK, res)
}

func SearchPlaces(ctx *gin.Context) {

	query := strings.TrimSpace(ctx.Query("text"))

	if len(query) < 3 {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Search query must contain at least 3 characters",
		})
		return
	}

	result, err := geoapify.SearchPlaces(
		ctx.Request.Context(),
		query,
	)

	if err != nil {
		ctx.JSON(http.StatusBadGateway, gin.H{
			"error": "Unable to retrieve place suggestions",
		})
		return
	}

	ctx.JSON(http.StatusOK, result)
}
