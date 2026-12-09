package external

import (
	"singlishwords/controller/apiv1"
	"singlishwords/service"

	"github.com/gin-gonic/gin"
)

const maxExternalCues = 100

type paramPostExternalCounts struct {
	Cues []string `json:"cues"`
}

// PostExternalCounts godoc
// @Summary Get additional response counts for the given cue words
// @Description Used only for labelling responses and calculating the Singlish score.
// @Tags External
// @Accept json
// @Produce json
// @Router /external-counts [post]
func PostExternalCounts(c *gin.Context) (apiv1.HttpStatus, interface{}) {
	var param paramPostExternalCounts
	if err := c.ShouldBindJSON(&param); err != nil {
		return apiv1.StatusPostParamError, nil
	}
	if len(param.Cues) > maxExternalCues {
		return apiv1.StatusPostParamError, nil
	}

	counts, err := service.GetExternalCounts(param.Cues)
	if err != nil {
		return apiv1.StatusFail(err.Error()), nil
	}
	return apiv1.StatusOK, counts
}