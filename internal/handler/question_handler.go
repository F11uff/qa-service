package handler

import (
    "encoding/json"
    "net/http"
    "regexp"
)

type QuestionHandler struct {
    questionReader QuestionReaderService
    questionWriter QuestionWriterService
    idPattern      *regexp.Regexp
}

func NewQuestionHandler(
    reader QuestionReaderService,
    writer QuestionWriterService,
) *QuestionHandler {
    return &QuestionHandler{
        questionReader: reader,
        questionWriter: writer,
        idPattern:      regexp.MustCompile(`^/questions/(\d+)$`),
    }
}

func (h *QuestionHandler) GetQuestions(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodGet {
        JSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
        return
    }

    questions, err := h.questionReader.GetAllQuestions(r.Context())
    if err != nil {
        JSONError(w, http.StatusInternalServerError, err.Error())
        return
    }

    JSONResponse(w, http.StatusOK, questions)
}

func (h *QuestionHandler) GetQuestion(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodGet {
        JSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
        return
    }

    id, err := ParseIDFromRequest(r, h.idPattern)
    if err != nil {
        JSONError(w, http.StatusBadRequest, "Invalid question ID")
        return
    }

    question, err := h.questionReader.GetQuestion(r.Context(), id)
    if err != nil {
        JSONError(w, http.StatusNotFound, "Question not found")
        return
    }

    JSONResponse(w, http.StatusOK, question)
}

func (h *QuestionHandler) CreateQuestion(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        JSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
        return
    }

    var request struct {
        Text string `json:"text"`
    }

    if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
        JSONError(w, http.StatusBadRequest, "Invalid request body")
        return
    }

    question, err := h.questionWriter.CreateQuestion(r.Context(), request.Text)
    if err != nil {
        JSONError(w, http.StatusBadRequest, err.Error())
        return
    }

    JSONResponse(w, http.StatusCreated, question)
}

func (h *QuestionHandler) DeleteQuestion(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodDelete {
        JSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
        return
    }

    id, err := ParseIDFromRequest(r, h.idPattern)
    if err != nil {
        JSONError(w, http.StatusBadRequest, "Invalid question ID")
        return
    }

    err = h.questionWriter.DeleteQuestion(r.Context(), id)
    if err != nil {
        JSONError(w, http.StatusInternalServerError, err.Error())
        return
    }

    w.WriteHeader(http.StatusNoContent)
}

func (h *QuestionHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
    switch {
    case r.URL.Path == "/questions" && r.Method == http.MethodGet:
        h.GetQuestions(w, r)
    case r.URL.Path == "/questions" && r.Method == http.MethodPost:
        h.CreateQuestion(w, r)
    case h.idPattern.MatchString(r.URL.Path) && r.Method == http.MethodGet:
        h.GetQuestion(w, r)
    case h.idPattern.MatchString(r.URL.Path) && r.Method == http.MethodDelete:
        h.DeleteQuestion(w, r)
    default:
        JSONError(w, http.StatusNotFound, "Endpoint not found")
    }
}