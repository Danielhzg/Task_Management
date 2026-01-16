package handler

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"backend-go/internal/model"

	"github.com/gin-gonic/gin"
)

type chatRequest struct {
	Question string `json:"question" binding:"required"`
}

type chatResponse struct {
	Answer string `json:"answer"`
}

type geminiPart struct {
	Text string `json:"text"`
}

type geminiContent struct {
	Role  string       `json:"role,omitempty"`
	Parts []geminiPart `json:"parts"`
}

type geminiRequest struct {
	Contents []geminiContent `json:"contents"`
}

type geminiResponse struct {
	Candidates []struct {
		Content geminiContent `json:"content"`
	} `json:"candidates"`
}

func (h *Handler) ChatWithTasks(c *gin.Context) {
	var req chatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var tasks []model.Task
	if err := h.db.Preload("Assignee").Find(&tasks).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal mengambil data task"})
		return
	}

	if len(tasks) == 0 {
		c.JSON(http.StatusOK, chatResponse{
			Answer: "Saat ini belum ada data task di sistem.",
		})
		return
	}

	var currentUserName string = "User"
	if uidAny, ok := c.Get("user_id"); ok {
		var uid uint
		switch v := uidAny.(type) {
		case float64:
			uid = uint(v)
		case int:
			uid = uint(v)
		case uint:
			uid = v
		}
		if uid != 0 {
			var u model.User
			if err := h.db.First(&u, uid).Error; err == nil {
				currentUserName = u.Name
			}
		}
	}

	var b strings.Builder
	for _, t := range tasks {
		fmt.Fprintf(
			&b,
			"- ID:%d | Judul:%s | Deskripsi:%s | Status:%s | Deadline:%s | Assignee:%s\n",
			t.ID,
			t.Title,
			strings.ReplaceAll(t.Description, "\n", " "),
			t.Status,
			t.Deadline.Format("2006-01-02"),
			t.Assignee.Name,
		)
	}

	ql := strings.ToLower(strings.TrimSpace(req.Question))
	if strings.Contains(ql, "halo") || strings.Contains(ql, "hai") || strings.Contains(ql, "hello") {
		greeting := fmt.Sprintf(
			"👋 Halo %s!\n\nSenang bisa membantu kamu mengelola task di aplikasi ini.\n\n"+
				"Kamu bisa menanyakan hal seperti:\n"+
				"• \"Tampilkan semua task yang belum selesai\"\n"+
				"• \"Berapa jumlah task yang sudah selesai?\"\n"+
				"• \"Tugas apa saja yang deadlinenya hari ini?\"\n"+
				"• \"Siapa assignee dari task <judul task>?\"",
			currentUserName,
		)
		c.JSON(http.StatusOK, chatResponse{Answer: greeting})
		return
	}
	answer := strings.TrimSpace(h.generateSimpleAnswer(tasks, req.Question))
	c.JSON(http.StatusOK, chatResponse{Answer: answer})
}

func (h *Handler) generateSimpleAnswer(tasks []model.Task, question string) string {
	questionLower := strings.ToLower(question)
	
	if strings.Contains(questionLower, "belum selesai") || strings.Contains(questionLower, "belum done") || 
	   strings.Contains(questionLower, "todo") || strings.Contains(questionLower, "in progress") ||
	   strings.Contains(questionLower, "pending") {
		var unfinished []model.Task
		for _, t := range tasks {
			if t.Status != model.StatusDone {
				unfinished = append(unfinished, t)
			}
		}
		if len(unfinished) == 0 {
			return "Tidak ada task yang belum selesai. Semua task sudah selesai!"
		}
		var b strings.Builder
		fmt.Fprintf(&b, "Ada %d task yang belum selesai:\n\n", len(unfinished))
		for _, t := range unfinished {
			fmt.Fprintf(&b, "• %s\n  Status: %s | Deadline: %s | Assignee: %s\n\n", 
				t.Title, t.Status, t.Deadline.Format("2006-01-02"), t.Assignee.Name)
		}
		return b.String()
	}
	
	// Cek pertanyaan tentang task yang sudah selesai
	if strings.Contains(questionLower, "sudah selesai") || strings.Contains(questionLower, "done") || 
	   strings.Contains(questionLower, "selesai") || strings.Contains(questionLower, "completed") {
		var done []model.Task
		for _, t := range tasks {
			if t.Status == model.StatusDone {
				done = append(done, t)
			}
		}
		if len(done) == 0 {
			return "Belum ada task yang sudah selesai."
		}
		var b strings.Builder
		fmt.Fprintf(&b, "Ada %d task yang sudah selesai:\n\n", len(done))
		for _, t := range done {
			fmt.Fprintf(&b, "• %s (Deadline: %s, Assignee: %s)\n", 
				t.Title, t.Deadline.Format("2006-01-02"), t.Assignee.Name)
		}
		return b.String()
	}
	
	// Cek pertanyaan tentang deadline hari ini
	if (strings.Contains(questionLower, "deadline") || strings.Contains(questionLower, "jatuh tempo")) && 
	   (strings.Contains(questionLower, "hari ini") || strings.Contains(questionLower, "today") || 
	    strings.Contains(questionLower, "sekarang")) {
		today := time.Now().Format("2006-01-02")
		var todayTasks []model.Task
		for _, t := range tasks {
			if t.Deadline.Format("2006-01-02") == today {
				todayTasks = append(todayTasks, t)
			}
		}
		if len(todayTasks) == 0 {
			return "Tidak ada task dengan deadline hari ini."
		}
		var b strings.Builder
		fmt.Fprintf(&b, "Ada %d task dengan deadline hari ini:\n\n", len(todayTasks))
		for _, t := range todayTasks {
			fmt.Fprintf(&b, "• %s\n  Status: %s | Assignee: %s\n\n", t.Title, t.Status, t.Assignee.Name)
		}
		return b.String()
	}
	
	// Cek pertanyaan tentang assignee spesifik
	if strings.Contains(questionLower, "assignee") || strings.Contains(questionLower, "penanggung jawab") {
		// Cek apakah menanyakan assignee dari task tertentu
		for _, t := range tasks {
			if strings.Contains(questionLower, strings.ToLower(t.Title)) {
				return fmt.Sprintf("Assignee untuk task '%s' adalah: %s", t.Title, t.Assignee.Name)
			}
		}
		// Jika tidak spesifik, tampilkan semua
		var b strings.Builder
		b.WriteString("Daftar assignee untuk semua task:\n\n")
		for _, t := range tasks {
			fmt.Fprintf(&b, "• %s → %s\n", t.Title, t.Assignee.Name)
		}
		return b.String()
	}
	
	// Cek pertanyaan tentang jumlah task
	if strings.Contains(questionLower, "berapa") || strings.Contains(questionLower, "jumlah") || 
	   strings.Contains(questionLower, "total") || strings.Contains(questionLower, "ada berapa") {
		var todoCount, inProgressCount, doneCount int
		for _, t := range tasks {
			switch t.Status {
			case model.StatusTodo:
				todoCount++
			case model.StatusInProgress:
				inProgressCount++
			case model.StatusDone:
				doneCount++
			}
		}
		return fmt.Sprintf("Total ada %d task di sistem:\n• Todo: %d\n• In Progress: %d\n• Done: %d", 
			len(tasks), todoCount, inProgressCount, doneCount)
	}
	
	// Cek pertanyaan tentang task tertentu berdasarkan judul
	for _, t := range tasks {
		if strings.Contains(questionLower, strings.ToLower(t.Title)) {
			return fmt.Sprintf("Task '%s':\n• Status: %s\n• Deskripsi: %s\n• Deadline: %s\n• Assignee: %s", 
				t.Title, t.Status, t.Description, t.Deadline.Format("2006-01-02"), t.Assignee.Name)
		}
	}
	
	// Default: tampilkan ringkasan semua task dengan format yang lebih baik
	var b strings.Builder
	b.WriteString(fmt.Sprintf("Ringkasan semua task (%d total):\n\n", len(tasks)))
	for i, t := range tasks {
		fmt.Fprintf(&b, "%d. %s\n   Status: %s | Deadline: %s | Assignee: %s\n\n", 
			i+1, t.Title, t.Status, t.Deadline.Format("2006-01-02"), t.Assignee.Name)
	}
	return b.String()
}

