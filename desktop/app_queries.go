package main

import (
	"fmt"

	"github.com/mkkurisu/NekoParse/core/models"
)

const starredListLimit = 1000

func optionalID(v int64) *int64 {
	if v <= 0 {
		return nil
	}
	return &v
}

// ListChats returns all imported chats.
func (a *App) ListChats() ([]models.ChatRecord, error) {
	database, _, err := a.requireDB()
	if err != nil {
		return nil, err
	}
	return database.ListChats()
}

// DeleteChat removes a chat; only app-managed media directories are deleted.
func (a *App) DeleteChat(chatID string) error {
	database, chatsDir, err := a.requireDB()
	if err != nil {
		return err
	}
	if err := database.DeleteChat(chatID, chatsDir); err != nil {
		return err
	}
	a.mu.Lock()
	if a.media != nil {
		a.media.InvalidateChat(chatID)
	}
	a.mu.Unlock()
	return nil
}

// ListParticipants returns chat participants ordered by the core.
func (a *App) ListParticipants(chatID string) ([]models.Participant, error) {
	database, _, err := a.requireDB()
	if err != nil {
		return nil, err
	}
	return database.ListParticipants(chatID)
}

// SetSelfParticipant marks "who am I" (<= 0 clears).
func (a *App) SetSelfParticipant(chatID string, participantID int64) error {
	database, _, err := a.requireDB()
	if err != nil {
		return err
	}
	return database.SetSelfParticipant(chatID, optionalID(participantID))
}

// SetLastReadSeq persists the last-read message sequence (<= 0 clears).
func (a *App) SetLastReadSeq(chatID string, seqID int64) error {
	database, _, err := a.requireDB()
	if err != nil {
		return err
	}
	return database.SetLastReadSeq(chatID, optionalID(seqID))
}

// GetMessagesPage returns a page of messages for the given query.
func (a *App) GetMessagesPage(chatID string, query models.PageQuery) (models.PageResult, error) {
	database, _, err := a.requireDB()
	if err != nil {
		return models.PageResult{}, err
	}
	return database.GetMessagesPage(chatID, query)
}

// SearchMessages runs a paginated FTS5 search.
func (a *App) SearchMessages(chatID, query string, limit, offset int) (models.SearchResult, error) {
	database, _, err := a.requireDB()
	if err != nil {
		return models.SearchResult{}, err
	}
	return database.SearchMessages(chatID, query, limit, offset)
}

// ListAvailableDates returns dates that contain messages.
func (a *App) ListAvailableDates(chatID string) ([]models.DateCount, error) {
	database, _, err := a.requireDB()
	if err != nil {
		return nil, err
	}
	return database.ListAvailableDates(chatID)
}

// GetFirstSeqForDate returns the first sequence ID on a date, or null.
func (a *App) GetFirstSeqForDate(chatID, dateKey string) (*int64, error) {
	database, _, err := a.requireDB()
	if err != nil {
		return nil, err
	}
	return database.GetFirstSeqForDate(chatID, dateKey)
}

// ToggleStar flips the starred flag of a message and returns the new state.
func (a *App) ToggleStar(chatID string, messageID int64) (bool, error) {
	database, _, err := a.requireDB()
	if err != nil {
		return false, err
	}
	_ = chatID // message IDs are globally unique; chatID kept for API symmetry
	return database.ToggleStar(messageID)
}

// ListStarredMessages returns starred messages of a chat.
func (a *App) ListStarredMessages(chatID string) ([]models.MessageRecord, error) {
	database, _, err := a.requireDB()
	if err != nil {
		return nil, err
	}
	return database.ListStarredMessages(chatID, starredListLimit, 0)
}

// ListMediaGallery returns a paginated media gallery page for a category.
func (a *App) ListMediaGallery(chatID, category string, limit, offset int) (models.GalleryPage, error) {
	database, _, err := a.requireDB()
	if err != nil {
		return models.GalleryPage{}, err
	}
	cat, ok := models.ParseMediaType(category)
	if !ok {
		return models.GalleryPage{}, fmt.Errorf("invalid gallery category: %q", category)
	}
	return database.ListMediaGallery(chatID, &cat, limit, offset)
}
