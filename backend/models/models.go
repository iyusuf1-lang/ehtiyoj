package models

import (
    "time"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type User struct {
    ID           uuid.UUID      `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
    Email        string         `gorm:"uniqueIndex;not null" json:"email"`
    Password     string         `gorm:"not null" json:"-"`
    FullName     string         `gorm:"not null" json:"fullName"`
    Role         string         `gorm:"default:doctor" json:"role"`
    Phone        string         `json:"phone"`
    IsActive     bool           `gorm:"default:true" json:"isActive"`
    LastLogin    *time.Time     `json:"lastLogin"`
    RefreshToken string         `json:"-"`
    CreatedAt    time.Time      `json:"createdAt"`
    UpdatedAt    time.Time      `json:"updatedAt"`
    DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

type Patient struct {
    ID               uuid.UUID      `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
    PINFL            string         `gorm:"uniqueIndex;size:14;not null" json:"pinfl"`
    FullName         string         `gorm:"not null" json:"fullName"`
    BirthDate        string         `gorm:"not null" json:"birthDate"`
    Gender           string         `gorm:"not null" json:"gender"`
    PatientType      string         `gorm:"not null" json:"patientType"`
    CardNumber       string         `json:"cardNumber"`
    AdmissionDate    string         `json:"admissionDate"`
    DischargeDate    string         `json:"dischargeDate"`
    Status           string         `gorm:"default:active" json:"status"`
    Phone            string         `json:"phone"`
    Address          string         `json:"address"`
    EmergencyContact string         `json:"emergencyContact"`
    Allergies        string         `json:"allergies"`
    ChronicDiseases  string         `json:"chronicDiseases"`
    BedDays          int            `gorm:"default:0" json:"bedDays"`
    CreatedAt        time.Time      `json:"createdAt"`
    UpdatedAt        time.Time      `json:"updatedAt"`
    DeletedAt        gorm.DeletedAt `gorm:"index" json:"-"`
}

type Medication struct {
    ID           uint   `gorm:"primaryKey" json:"id"`
    Name         string `gorm:"not null" json:"name"`
    NameRu       string `gorm:"not null" json:"nameRu"`
    Category     string `gorm:"not null" json:"category"`
    Form         string `gorm:"not null" json:"form"`
    Dosage       string `gorm:"not null" json:"dosage"`
    IsControlled bool   `gorm:"default:false" json:"isControlled"`
    IsActive     bool   `gorm:"default:true" json:"isActive"`
}

type Prescription struct {
    ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
    PatientID      uuid.UUID `json:"patientId"`
    MedicationID   uint      `json:"medicationId"`
    DiagnosisID    uint      `json:"diagnosisId"`
    PrescribedDate string    `json:"prescribedDate"`
    DosageAmount   string    `json:"dosageAmount"`
    Frequency      string    `json:"frequency"`
    Route          string    `json:"route"`
    Status         string    `gorm:"default:active" json:"status"`
    TNValue        string    `json:"tnValue"`
    MBValue        string    `json:"mbValue"`
    SVValue        string    `json:"svValue"`
    Notes          string    `json:"notes"`
    DoctorID       uuid.UUID `json:"doctorId"`
    CreatedAt      time.Time `json:"createdAt"`
}

type Diagnosis struct {
    ID     uint   `gorm:"primaryKey" json:"id"`
    Code   string `gorm:"uniqueIndex" json:"code"`
    NameUz string `json:"nameUz"`
    NameRu string `json:"nameRu"`
}
