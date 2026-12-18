package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/scientist-v08/bphs/constants"
	"github.com/scientist-v08/bphs/dto"
	"github.com/scientist-v08/bphs/services/bhavaLords"
	"github.com/scientist-v08/bphs/services/houses"
)

func GetAllHouseEffects(c *gin.Context) {
	// 1. Obtain the request body from the post request and validate them.
	var req dto.HouseEffectsReqBody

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

	rahu := dto.AllRaashis(req.RahuPlacement)
	ketu := dto.AllRaashis(req.KetuPlacement)

	if ketu != constants.OppositeAspectsStore[rahu] {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "validation failed",
			"details": []string{"Rahu and Ketu must always be diagonally opposite to each other"},
		})
		return
	}

	// 2. Obtain the results
	result := houses.CalculateHouseEffects(&req)

	// 3. Proceed with the response
	c.JSON(http.StatusOK, result)
}

func BhavaLordEffectsHandler(c *gin.Context) {
	var req dto.BhavaLordAndShadBalaReqBody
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

	c.JSON(http.StatusOK, bhavaLords.CalculateBhavaLordEffects(req))
}
