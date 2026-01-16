package handler

import (
	"net/http"
	"time"

	"backend-go/internal/model"

	"github.com/gin-gonic/gin"
)

type taskRequest struct {
	Title       string            `json:"title" binding:"required"`
	Description string            `json:"description"`
	Status      model.TaskStatus  `json:"status" binding:"omitempty,oneof=TODO IN_PROGRESS DONE"`
	Deadline    time.Time         `json:"deadline" binding:"required"`
	AssigneeID  uint              `json:"assignee_id" binding:"omitempty"`
}

func (h *Handler) ListTasks(c *gin.Context) {
	var tasks []model.Task
	if err := h.db.Preload("Assignee").Order("deadline asc").Find(&tasks).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch tasks"})
		return
	}
	c.JSON(http.StatusOK, tasks)
}

func (h *Handler) CreateTask(c *gin.Context) {
	var req taskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.AssigneeID == 0 {
		if uidAny, ok := c.Get("user_id"); ok {
			switch v := uidAny.(type) {
			case float64:
				req.AssigneeID = uint(v)
			case int:
				req.AssigneeID = uint(v)
			case uint:
				req.AssigneeID = v
			}
		}
	}

	task := model.Task{
		Title:       req.Title,
		Description: req.Description,
		Status:      defaultStatus(req.Status),
		Deadline:    req.Deadline,
		AssigneeID:  req.AssigneeID,
	}

	if err := h.db.Create(&task).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create task"})
		return
	}

	c.JSON(http.StatusCreated, task)
}

func (h *Handler) GetTaskByID(c *gin.Context) {
	id := c.Param("id")

	var task model.Task
	if err := h.db.Preload("Assignee").First(&task, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	}

	c.JSON(http.StatusOK, task)
}

func (h *Handler) UpdateTask(c *gin.Context) {
	id := c.Param("id")

	var req taskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var task model.Task
	if err := h.db.First(&task, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	}

	task.Title = req.Title
	task.Description = req.Description
	task.Status = defaultStatus(req.Status)
	task.Deadline = req.Deadline
	if req.AssigneeID != 0 {
		task.AssigneeID = req.AssigneeID
	}

	if err := h.db.Save(&task).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update task"})
		return
	}

	c.JSON(http.StatusOK, task)
}

func (h *Handler) DeleteTask(c *gin.Context) {
	id := c.Param("id")

	if err := h.db.Delete(&model.Task{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete task"})
		return
	}

	c.Status(http.StatusNoContent)
}

func defaultStatus(status model.TaskStatus) model.TaskStatus {
	if status == "" {
		return model.StatusTodo
	}
	return status
}

