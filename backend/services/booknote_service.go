package services

import (
	"errors"
	"strings"

	"backend/config"
	"backend/models"
)
func GetAllNotes() ([]models.BookNote, error) {
	var notes []models.BookNote
	result := config.DB.Order("id DESC").Find(&notes)

	if result.Error != nil {
		return nil, result.Error
	}
	return notes, nil
}
func CreateNote(note *models.BookNote) (*models.BookNote, error) {

	// ✅ Basic Validation
	if strings.TrimSpace(note.Title) == "" {
		return nil, errors.New("judul buku tidak boleh kosong")
	}

	if note.Rate < 1 || note.Rate > 5 {
		return nil, errors.New("rate harus antara 1 - 5")
	}

	// ✅ Hitung otomatis jika halaman terbalik
	if note.PageFrom > note.PageTo {
		note.PageFrom, note.PageTo = note.PageTo, note.PageFrom
	}

	// ✅ Save to DB
	result := config.DB.Create(note)
	if result.Error != nil {
		return nil, result.Error
	}

	return note, nil
}
func UpdateNote(id string, updated *models.BookNote) (*models.BookNote, error) {
	var existing models.BookNote

	// ✅ Cari data berdasarkan ID
	if err := config.DB.First(&existing, id).Error; err != nil {
		return nil, errors.New("data tidak ditemukan")
	}

	// ✅ Basic validation
	if updated.Rate < 1 || updated.Rate > 5 {
		return nil, errors.New("rate harus antara 1 - 5")
	}

	// ✅ Sanitasi judul
	updated.Title = strings.TrimSpace(updated.Title)

	// ✅ Pastikan ID tetap
	updated.ID = existing.ID

	// ✅ Save to DB
	if err := config.DB.Save(updated).Error; err != nil {
		return nil, err
	}

	return updated, nil
}
func DeleteNote(id string) error {
	result := config.DB.Delete(&models.BookNote{}, id)
	if result.Error != nil {
		return result.Error
	}
	return nil
}
	func GetNoteByID(id string) (*models.BookNote, error) {
	var note models.BookNote

	err := config.DB.First(&note, id).Error
	if err != nil {
		return nil, errors.New("catatan tidak ditemukan")
	}

	return &note, nil
}
