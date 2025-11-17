package handler

import (
    "encoding/json"
    "net/http"
    "regexp"
)

type AnswerHandler struct {
    answerReader      AnswerReaderService
    answerWriter      AnswerWriterService
    answerIDPattern   *regexp.Regexp
    questionIDPattern *regexp.Regexp
}

func NewAnswerHandler(
    reader AnswerReaderService,
    writer AnswerWriterService,
) *AnswerHandler {
    return &AnswerHandler{
        answerReader:      reader,
        answerWriter:      writer,
        answerIDPattern:   regexp.MustCompile(`^/answers/(\d+)$`),
        questionIDPattern: regexp.MustCompile(`^/questions/(\d+)/answers$`),
    }
}

func (h *AnswerHandler) CreateAnswer(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        JSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
        return
    }

    questionID, err := ParseIDFromRequest(r, h.questionIDPattern)
    if err != nil {
        JSONError(w, http.StatusBadRequest, "Invalid question ID")
        return
    }

    var request struct {
        UserID string `json:"user_id"`
        Text   string `json:"text"`
    }

    if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
        JSONError(w, http.StatusBadRequest, "Invalid request body")
        return
    }

    answer, err := h.answerWriter.CreateAnswer(r.Context(), questionID, request.UserID, request.Text)
    if err != nil {
        status := http.StatusInternalServerError
        if err.Error() == "question not found" {
            status = http.StatusNotFound
        }
        JSONError(w, status, err.Error())
        return
    }

    JSONResponse(w, http.StatusCreated, answer)
}

func (h *AnswerHandler) GetAnswer(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodGet {
        JSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
        return
    }

    id, err := ParseIDFromRequest(r, h.answerIDPattern)
    if err != nil {
        JSONError(w, http.StatusBadRequest, "Invalid answer ID")
        return
    }

    answer, err := h.answerReader.GetAnswer(r.Context(), id)
    if err != nil {
        JSONError(w, http.StatusNotFound, "Answer not found")
        return
    }

    JSONResponse(w, http.StatusOK, answer)
}

func (h *AnswerHandler) DeleteAnswer(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodDelete {
        JSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
        return
    }

    id, err := ParseIDFromRequest(r, h.answerIDPattern)
    if err != nil {
        JSONError(w, http.StatusBadRequest, "Invalid answer ID")
        return
    }

    err = h.answerWriter.DeleteAnswer(r.Context(), id)
    if err != nil {
        JSONError(w, http.StatusInternalServerError, err.Error())
        return
    }

    w.WriteHeader(http.StatusNoContent)
}

func (h *AnswerHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
    switch {
    case h.questionIDPattern.MatchString(r.URL.Path) && r.Method == http.MethodPost:
        h.CreateAnswer(w, r)
    case h.answerIDPattern.MatchString(r.URL.Path) && r.Method == http.MethodGet:
        h.GetAnswer(w, r)
    case h.answerIDPattern.MatchString(r.URL.Path) && r.Method == http.MethodDelete:
        h.DeleteAnswer(w, r)
    default:
        JSONError(w, http.StatusNotFound, "Endpoint not found")
    }
}