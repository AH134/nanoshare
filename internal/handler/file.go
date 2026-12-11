package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/AH134/nanoshare/internal/database"
	"github.com/AH134/nanoshare/internal/response"
	"github.com/AH134/nanoshare/internal/session"
	"github.com/AH134/nanoshare/internal/storage"
	"github.com/AH134/nanoshare/internal/token"
	"github.com/alexedwards/scs/v2"
)

const DefaultFileKey = "file"

type FileHandler struct {
	files          *database.FileRepository
	links          *database.LinkRepository
	sessionManager *scs.SessionManager
	storage        storage.Storage
	uploadTimeout  time.Duration
	logger         *slog.Logger
}

func NewFileHandler(files *database.FileRepository, links *database.LinkRepository, sessionManager *scs.SessionManager, storage storage.Storage, uploadTimeout time.Duration, logger *slog.Logger) *FileHandler {
	return &FileHandler{
		files:          files,
		links:          links,
		sessionManager: sessionManager,
		storage:        storage,
		uploadTimeout:  uploadTimeout,
		logger:         logger.With("handler", "file"),
	}
}

func (h *FileHandler) Upload(w http.ResponseWriter, r *http.Request) {
	rc := http.NewResponseController(w)

	if err := rc.SetReadDeadline(time.Now().Add(h.uploadTimeout)); err != nil {
		h.logger.Error("Failed to set upload read deadline", "error", err)
		response.InternalError(w, h.logger, "failed to initialize upload", err)
		return
	}

	userID := h.sessionManager.GetInt64(r.Context(), session.DefaultUserIDKey)

	// limit memory usage to 32mb
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		h.logger.Warn("failed to parse multipart form", "error", err)
		if r.MultipartForm != nil {
			r.MultipartForm.RemoveAll()
		}
		response.Error(w, http.StatusBadRequest, response.APIError{
			Code:    "INVALID_MULTIPART_FORM",
			Message: "Failed to process the uploaded form data.",
		})
		return
	}
	defer r.MultipartForm.RemoveAll()

	if err := rc.SetWriteDeadline(time.Now().Add(h.uploadTimeout)); err != nil {
		h.logger.Error("Failed to set upload write deadline", "error", err)
		response.InternalError(w, h.logger, "failed to initialize upload", err)
		return
	}

	file, fileHeader, err := r.FormFile(DefaultFileKey)
	if errors.Is(err, http.ErrMissingFile) {
		h.logger.Warn("missing file in upload request", "error", err)
		response.Error(w, http.StatusBadRequest, response.APIError{
			Code:    "MISSING_FILE",
			Message: "The required file parameter is missing from the request.",
		})
		return
	}
	if err != nil {
		h.logger.Warn("invalid multipart form", "error", err)
		response.Error(w, http.StatusBadRequest, response.APIError{
			Code:    "INVALID_MULTIPART_FORM",
			Message: "Failed to process the uploaded form data.",
		})
		return
	}
	defer file.Close()

	var linkOptions LinkRequest
	if lo := r.FormValue("linkOptions"); lo != "" {
		if err := json.Unmarshal([]byte(lo), &linkOptions); err != nil {
			h.logger.Warn("invalid linkOptions payload", "error", err)

			errMsg := fmt.Sprintf("Failed to parse link options. Max downloads needs to be an integer value (or unlimited) and date needs to be before %s", time.Now().Format(time.DateTime))
			validationErrors := map[string]string{
				"max_downloads": "Must be a valid integer value or leave it blank for unlimited.",
				"expires_at":    fmt.Sprintf("Must be a date before %s", time.Now()),
			}
			response.Error(w, http.StatusBadRequest, response.APIError{
				Code:    "INVALID_LINK_OPTIONS",
				Message: errMsg,
				Fields:  validationErrors,
			})
			return
		}
	}

	storageKey, err := token.Generate(token.DefaultLength)
	if err != nil {
		response.InternalError(w, h.logger, "failed to generate token for file", err)
		return
	}

	linkToken, err := token.Generate(token.DefaultLength)
	if err != nil {
		response.InternalError(w, h.logger, "failed to generate token for file", err)
		return
	}

	if err := h.storage.Save(r.Context(), storageKey, file); err != nil {
		h.logger.Error("failed to save file to storage", "storage_key", storageKey, "error", err)
		response.Error(w, http.StatusInternalServerError, response.APIError{
			Code:    "INTERNAL_ERROR",
			Message: "An error occurred while saving your uploaded file(s).",
		})
		return
	}

	mimeType := fileHeader.Header.Get("Content-Type")
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}

	uploadedFile, err := h.files.Create(database.UploadedFile{
		OwnerID:          userID,
		OriginalFilename: fileHeader.Filename,
		StorageKey:       storageKey,
		SizeBytes:        fileHeader.Size,
		MimeType:         mimeType,
	})
	if err != nil {
		// remove from storage if failed to save to db
		if delErr := h.storage.Delete(r.Context(), storageKey); delErr != nil {
			h.logger.Error("failed to clean up orphaned file", "storage_key", storageKey, "file", file, "error", delErr)
		}

		response.InternalError(w, h.logger, "failed to save file to database", err)
		return
	}

	var maxDownloads database.Nullable[int64]
	if linkOptions.MaxDownloads != nil {
		maxDownloads.Valid = true
		maxDownloads.V = *linkOptions.MaxDownloads
	}

	var expiresAt database.Nullable[time.Time]
	if linkOptions.ExpiresAt != nil {
		expiresAt.Valid = true
		expiresAt.V = *linkOptions.ExpiresAt

	}

	link, err := h.links.Create(database.Link{
		FileID:       uploadedFile.ID,
		Token:        linkToken,
		MaxDownloads: maxDownloads,
		ExpiresAt:    expiresAt,
	})
	if err != nil {
		if delErr := h.files.DeleteByID(uploadedFile.ID); delErr != nil {
			h.logger.Error("failed to clean up orphaned file from database", "file_id", uploadedFile.ID, "error", delErr)
		}
		if delErr := h.storage.Delete(r.Context(), storageKey); delErr != nil {
			h.logger.Error("failed to clean up orphaned storage object", "storage_key", storageKey, "error", delErr)
		}
		response.InternalError(w, h.logger, "failed to create link", err)
		return
	}

	uploadedFile.Links = append(uploadedFile.Links, *link)
	response.Success(w, http.StatusCreated, uploadedFile)
}

func (h *FileHandler) Delete(w http.ResponseWriter, r *http.Request) {
	value := r.PathValue("id")
	fileID, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		h.logger.Warn("failed to parse file id", "file_id", value, "error", err)
		response.Error(w, http.StatusBadRequest, response.APIError{
			Code:    "BAD_REQUEST",
			Message: "Failed to parse file id",
		})
		return
	}

	storageKey, err := h.files.GetStorageKey(fileID)
	if errors.Is(err, database.ErrNotFound) {
		h.logger.Error("failed to look up file", "file_id", fileID, "error", err)
		response.Error(w, http.StatusNotFound, response.APIError{
			Code:    "NOT_FOUND",
			Message: "File not found",
		})
		return
	}
	if err != nil {
		h.logger.Error("failed to look up file", "file_id", fileID, "error", err)
		response.InternalError(w, h.logger, "failed to delete file", err)
		return
	}

	if err := h.storage.Delete(r.Context(), storageKey); err != nil {
		h.logger.Error("failed to delete storage object", "storage_key", storageKey, "error", err)
		response.InternalError(w, h.logger, "failed to delete file", err)
		return
	}

	if err := h.files.DeleteByID(fileID); err != nil {
		h.logger.Error("failed to delete file from database", "file_id", fileID, "error", err)
		response.InternalError(w, h.logger, "failed to delete file", err)
		return
	}

	response.Success(w, http.StatusOK, struct{}{})
}

func (h *FileHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := h.sessionManager.GetInt64(r.Context(), session.DefaultUserIDKey)

	files, err := h.files.GetAllByOwnerID(userID)
	if err != nil {
		h.logger.Error("failed to get files by owner ID", "user_id", userID, "error", err)
		response.Error(w, http.StatusInternalServerError, response.APIError{
			Code:    "INTERNAL_ERROR",
			Message: "Failed to fetch files.",
		})
		return
	}

	fileIDs := make([]int64, len(files))
	fileByID := make(map[int64]*database.UploadedFile, len(files))
	for i := range files {
		fileIDs[i] = files[i].ID
		fileByID[files[i].ID] = &files[i]
	}

	links, err := h.links.GetAllByFileIDs(fileIDs)
	if err != nil {
		h.logger.Error("failed to get links by fileID", "file_id", userID, "error", err)
		response.Error(w, http.StatusInternalServerError, response.APIError{
			Code:    "INTERNAL_ERROR",
			Message: "Failed to fetch links.",
		})
		return
	}

	for _, link := range links {
		if file, ok := fileByID[link.FileID]; ok {
			file.Links = append(file.Links, link)
		}
	}

	response.Success(w, http.StatusOK, files)
}
