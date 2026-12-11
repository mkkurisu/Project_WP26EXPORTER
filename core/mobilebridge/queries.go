package mobilebridge

import (
	"fmt"

	"github.com/mkkurisu/NekoParse/core/models"
)

// ListChats returns JSON []models.ChatRecord.
func (m *MobileCore) ListChats() (string, error) {
	database, _, err := m.requireDB()
	if err != nil {
		return "", err
	}
	chats, err := database.ListChats()
	if err != nil {
		return "", err
	}
	return marshalJSON(chats)
}

// ListParticipants returns JSON []models.Participant.
func (m *MobileCore) ListParticipants(chatID string) (string, error) {
	database, _, err := m.requireDB()
	if err != nil {
		return "", err
	}
	parts, err := database.ListParticipants(chatID)
	if err != nil {
		return "", err
	}
	return marshalJSON(parts)
}

// GetMessagesPage returns JSON models.PageResult.
func (m *MobileCore) GetMessagesPage(chatID, mode string, anchorSeq int64, pageSize int) (string, error) {
	database, _, err := m.requireDB()
	if err != nil {
		return "", err
	}
	res, err := database.GetMessagesPage(chatID, models.PageQuery{
		Mode:      models.PageMode(mode),
		AnchorSeq: anchorSeq,
		PageSize:  pageSize,
	})
	if err != nil {
		return "", err
	}
	return marshalJSON(res)
}

// SearchMessages returns JSON models.SearchResult.
func (m *MobileCore) SearchMessages(chatID, query string, limit, offset int) (string, error) {
	database, _, err := m.requireDB()
	if err != nil {
		return "", err
	}
	res, err := database.SearchMessages(chatID, query, limit, offset)
	if err != nil {
		return "", err
	}
	return marshalJSON(res)
}

// ListAvailableDates returns JSON []models.DateCount.
func (m *MobileCore) ListAvailableDates(chatID string) (string, error) {
	database, _, err := m.requireDB()
	if err != nil {
		return "", err
	}
	dates, err := database.ListAvailableDates(chatID)
	if err != nil {
		return "", err
	}
	return marshalJSON(dates)
}

// GetFirstSeqForDate returns JSON {"seq_id": <int64|null>}.
func (m *MobileCore) GetFirstSeqForDate(chatID, dateKey string) (string, error) {
	database, _, err := m.requireDB()
	if err != nil {
		return "", err
	}
	seq, err := database.GetFirstSeqForDate(chatID, dateKey)
	if err != nil {
		return "", err
	}
	return marshalJSON(struct {
		SeqID *int64 `json:"seq_id"`
	}{SeqID: seq})
}

// ToggleStar toggles star state and returns JSON {"is_starred": bool}.
func (m *MobileCore) ToggleStar(messageID int64) (string, error) {
	database, _, err := m.requireDB()
	if err != nil {
		return "", err
	}
	starred, err := database.ToggleStar(messageID)
	if err != nil {
		return "", err
	}
	return marshalJSON(struct {
		IsStarred bool `json:"is_starred"`
	}{IsStarred: starred})
}

// ListStarred returns JSON []models.MessageRecord.
func (m *MobileCore) ListStarred(chatID string, limit, offset int) (string, error) {
	database, _, err := m.requireDB()
	if err != nil {
		return "", err
	}
	items, err := database.ListStarredMessages(chatID, limit, offset)
	if err != nil {
		return "", err
	}
	return marshalJSON(items)
}

// ListMediaGallery returns JSON models.GalleryPage.
func (m *MobileCore) ListMediaGallery(chatID, category string, limit, offset int) (string, error) {
	database, _, err := m.requireDB()
	if err != nil {
		return "", err
	}
	var catPtr *models.GalleryCategory
	if category != "" {
		cat, ok := models.ParseMediaType(category)
		if !ok {
			return "", fmt.Errorf("invalid gallery category: %q", category)
		}
		catPtr = &cat
	}
	page, err := database.ListMediaGallery(chatID, catPtr, limit, offset)
	if err != nil {
		return "", err
	}
	return marshalJSON(page)
}

// SetSelfParticipant updates self_participant_id (pass <= 0 to clear).
func (m *MobileCore) SetSelfParticipant(chatID string, participantID int64) error {
	database, _, err := m.requireDB()
	if err != nil {
		return err
	}
	var ptr *int64
	if participantID > 0 {
		ptr = &participantID
	}
	return database.SetSelfParticipant(chatID, ptr)
}

// SetLastReadSeq updates last_read_seq_id (pass <= 0 to clear).
func (m *MobileCore) SetLastReadSeq(chatID string, seqID int64) error {
	database, _, err := m.requireDB()
	if err != nil {
		return err
	}
	var ptr *int64
	if seqID > 0 {
		ptr = &seqID
	}
	return database.SetLastReadSeq(chatID, ptr)
}

// DeleteChat removes chat metadata and managed media directory if applicable.
func (m *MobileCore) DeleteChat(chatID string) error {
	database, chatsDir, err := m.requireDB()
	if err != nil {
		return err
	}
	return database.DeleteChat(chatID, chatsDir)
}
