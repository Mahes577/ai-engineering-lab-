package httpapi
import("net/http";"github.com/gin-gonic/gin")
type errorBody struct{Code string `json:"code"`;Message string `json:"message"`}
func respond(c *gin.Context,status int,data any){c.JSON(status,gin.H{"data":data})}
func fail(c *gin.Context,status int,code,message string){c.AbortWithStatusJSON(status,gin.H{"error":errorBody{code,message}})}
func badRequest(c *gin.Context){fail(c,http.StatusBadRequest,"invalid_request","Request body or parameters are invalid.")}
