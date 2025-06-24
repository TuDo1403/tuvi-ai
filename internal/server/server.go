package server

import (
	"fmt"
	"net/http"
	"time"

	"github.com/ethereum/go-ethereum/log"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"tuvi/internal/config"
	"tuvi/internal/tool"
	"tuvi/internal/tool/datetime"
)

// Server wraps the business logic and provides HTTP endpoints
type Server struct {
	tool   *tool.Tool
	config *config.Config
	logger log.Logger
}

// NewServer creates a new HTTP server instance
func NewServer(t *tool.Tool, globalConfig *config.Config) *Server {
	return &Server{
		tool:   t,
		config: globalConfig,
		logger: globalConfig.GetLoggerForComponent("HTTPServer"),
	}
}

// RegisterRoutes attaches all endpoints to the supplied Gin engine
func (s *Server) RegisterRoutes(r *gin.Engine) {
	// Swagger UI at /swagger/index.html
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Static files
	r.GET("/privacy", func(c *gin.Context) {
		c.File("static/privacy.html")
	})

	// API endpoints
	r.POST("/shift-time", s.shiftTime)
	r.POST("/lookup-tuvi", s.lookupTuVi)
	r.POST("/generate-tuvi-chart", s.generateTuViChart)

	s.logger.Info("Routes registered successfully")
}

//──────────────────────────────────────────────────────────────────────────────
// Request/Response types
//──────────────────────────────────────────────────────────────────────────────

type ShiftTimeRequest struct {
	Years  int        `json:"years"  example:"1"`
	Months int        `json:"months" example:"0"`
	Weeks  int        `json:"weeks"  example:"0"`
	Days   int        `json:"days"   example:"-2"`
	Hours  int        `json:"hours"  example:"3"`
	Ref    *time.Time `json:"ref"    example:"2025-04-25T12:00:00Z"`
	Layout string     `json:"layout" example:"2006-01-02 15:04"`
}

type ShiftTimeResponse struct {
	Formatted string `json:"formatted" example:"2026-04-23 15:00"`
}

type LookupRequest struct {
	Question string `json:"question" binding:"required,min=1"`
}

type LookupResponse struct {
	Answer string `json:"answer"`
}

type ChartRequest struct {
	Minute            int  `json:"minute"             example:"30"`
	Hour              int  `json:"hour"               example:"13"`
	Day               int  `json:"day"                example:"14"`
	Month             int  `json:"month"              example:"3"`
	Year              int  `json:"year"               example:"2000"`
	BirthDateIsSolar  bool `json:"birth_date_solar"   example:"true"`
	Male              bool `json:"male"               example:"true"`
	AskingDay         int  `json:"asking_day"         example:"0"`
	AskingMonth       int  `json:"asking_month"       example:"0"`
	AskingYear        int  `json:"asking_year"        example:"0"`
	AskingDateIsSolar bool `json:"asking_date_solar" example:"false"`
}

type ChartResponse struct {
	Detail string `json:"detail"`
}

// ErrorResponse is returned for all errors so that the schema is predictable
type ErrorResponse struct {
	Message string `json:"message" example:"something went wrong"`
}

//──────────────────────────────────────────────────────────────────────────────
// Handlers
//──────────────────────────────────────────────────────────────────────────────

// @Summary      Shift time by a relative offset
// @Description  Returns the formatted date string produced by ShiftTime.
// @Tags         datetime
// @Accept       json
// @Produce      json
// @Param        request  body      ShiftTimeRequest   true  "Offset params"
// @Success      200      {object}  ShiftTimeResponse
// @Failure      400      {object}  ErrorResponse
// @Router       /shift-time [post]
func (s *Server) shiftTime(c *gin.Context) {
	var req ShiftTimeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		s.logger.Error("Failed to bind JSON for shift-time", "error", err)
		c.JSON(http.StatusBadRequest, ErrorResponse{Message: err.Error()})
		return
	}

	// assume zero ref means time.Now()
	ref := time.Now()
	if req.Ref != nil {
		ref = *req.Ref
	}

	// Create time shift parameters
	params := tool.TimeShiftParams{
		Years:   req.Years,
		Months:  req.Months,
		Weeks:   req.Weeks,
		Days:    req.Days,
		Hours:   req.Hours,
		RefTime: ref,
		Layout:  req.Layout,
	}

	// Use the internal shift time logic
	_, formatted := datetime.Shift(datetime.RelativeRequest{
		Years:  params.Years,
		Months: params.Months,
		Weeks:  params.Weeks,
		Days:   params.Days,
		Hours:  params.Hours,
		Ref:    params.RefTime,
		Layout: params.Layout,
	})

	s.logger.Debug("Time shift request processed", "formatted", formatted)
	c.JSON(http.StatusOK, ShiftTimeResponse{Formatted: formatted})
}

// @Summary      Query Tử Vi knowledge base
// @Tags         tuvi
// @Accept       json
// @Produce      json
// @Param        request  body      LookupRequest   true  "Questions"
// @Success      200      {object}  LookupResponse
// @Failure      400      {object}  ErrorResponse
// @Failure      500      {object}  ErrorResponse
// @Router       /lookup-tuvi [post]
func (s *Server) lookupTuVi(c *gin.Context) {
	var req LookupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		s.logger.Error("Failed to bind JSON for lookup-tuvi", "error", err)
		c.JSON(http.StatusBadRequest, ErrorResponse{Message: err.Error()})
		return
	}

	// Get the knowledge agent and process the query
	agent, err := s.tool.GetAgent("tuvi_knowledge_agent")
	if err != nil {
		s.logger.Error("Knowledge agent not available", "error", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{Message: "Knowledge agent not available"})
		return
	}

	// Start streaming consumer
	done := make(chan bool)
	go s.consumeAgentStreams(agent, "knowledge_agent", done)

	ans, err := agent.ProcessUserQuery(req.Question)

	// Stop streaming consumer
	close(done)

	if err != nil {
		s.logger.Error("Failed to process knowledge query", "error", err, "question", req.Question)
		c.JSON(http.StatusInternalServerError, ErrorResponse{Message: err.Error()})
		return
	}

	s.logger.Debug("Knowledge query processed successfully", "question", req.Question)
	c.JSON(http.StatusOK, LookupResponse{Answer: ans})
}

// @Summary      Generate a Tử Vi chart
// @Tags         tuvi
// @Accept       json
// @Produce      json
// @Param        request  body      ChartRequest   true  "Input params"
// @Success      200      {object}  ChartResponse
// @Failure      400      {object}  ErrorResponse
// @Failure      500      {object}  ErrorResponse
// @Router       /generate-tuvi-chart [post]
func (s *Server) generateTuViChart(c *gin.Context) {
	var req ChartRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		s.logger.Error("Failed to bind JSON for generate-tuvi-chart", "error", err)
		c.JSON(http.StatusBadRequest, ErrorResponse{Message: err.Error()})
		return
	}

	// Create a query for the master agent to generate the chart
	query := fmt.Sprintf("Generate a TuVi chart for birth time %d:%d on %d/%d/%d (solar: %t), gender: male=%t, asking about %d/%d/%d (solar: %t)",
		req.Hour, req.Minute, req.Day, req.Month, req.Year, req.BirthDateIsSolar, req.Male,
		req.AskingDay, req.AskingMonth, req.AskingYear, req.AskingDateIsSolar)

	// Get the master agent and process the query
	agent, err := s.tool.GetAgent("tuvi_master_agent")
	if err != nil {
		s.logger.Error("Master agent not available", "error", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{Message: "Master agent not available"})
		return
	}

	// Start streaming consumer
	done := make(chan bool)
	go s.consumeAgentStreams(agent, "master_agent", done)

	detail, err := agent.ProcessUserQuery(query)

	// Stop streaming consumer
	close(done)

	if err != nil {
		s.logger.Error("Failed to process chart generation query", "error", err, "query", query)
		c.JSON(http.StatusInternalServerError, ErrorResponse{Message: err.Error()})
		return
	}

	s.logger.Debug("Chart generation query processed successfully", "query", query)
	c.JSON(http.StatusOK, ChartResponse{Detail: detail})
}

// consumeAgentStreams consumes and logs streaming output from agents
func (s *Server) consumeAgentStreams(agent tool.AgentInterface, agentName string, done <-chan bool) {
	// Check if agent supports streaming (has BaseAgent methods)
	type StreamingAgent interface {
		GetStreamChannel() <-chan string
		GetDebugChannel() <-chan string
	}

	streamingAgent, ok := agent.(StreamingAgent)
	if !ok {
		return // Agent doesn't support streaming
	}

	streamCh := streamingAgent.GetStreamChannel()
	debugCh := streamingAgent.GetDebugChannel()

	for {
		select {
		case msg, ok := <-streamCh:
			if ok {
				s.logger.Info("Agent stream", "agent", agentName, "message", msg)
			}
		case debug, ok := <-debugCh:
			if ok {
				s.logger.Debug("Agent debug", "agent", agentName, "message", debug)
			}
		case <-done:
			// Drain remaining messages
			for {
				select {
				case msg, ok := <-streamCh:
					if ok {
						s.logger.Info("Agent stream", "agent", agentName, "message", msg)
					} else {
						return
					}
				case debug, ok := <-debugCh:
					if ok {
						s.logger.Debug("Agent debug", "agent", agentName, "message", debug)
					}
				default:
					return
				}
			}
		}
	}
}
