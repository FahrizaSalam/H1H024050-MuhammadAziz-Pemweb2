package handler

type PermintaanMatakuliah struct {
	ProgramStudiID uint   `json:"program_studi_id" validate:"required,gte=1"`
	Kode           string `json:"kode" validate:"required,min=3,max=10"`
	Nama           string `json:"nama" validate:"required,min=3,max=100"`
	Sks            int    `json:"sks" validate:"required,gte=1,lte=6"`
	Semester       int    `json:"semester" validate:"required,gte=1,lte=8"`
}
