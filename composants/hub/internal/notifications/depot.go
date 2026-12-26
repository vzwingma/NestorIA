package notifications

// Téléphones inscrits et envois déjà faits, dans notifications.json (0600).
// Le fichier n'entre pas dans la sauvegarde : chaque téléphone se réinscrit.

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/secrets"
)

// Fichier est le nom du fichier dans le dossier des données.
const Fichier = "notifications.json"

type telephone struct {
	ID        string    `json:"id"`
	Adresse   string    `json:"adresse"`
	Actives   bool      `json:"actives"`
	Sujet     string    `json:"sujet"`
	InscritLe time.Time `json:"inscritLe"`
	VuLe      time.Time `json:"vuLe"`
	// Envois : par alerte, ce qui a été envoyé à ce téléphone.
	Envois map[string]envoi `json:"envois,omitempty"`
	// Conditions : dernière notification de chaque condition (type et cible).
	Conditions map[string]time.Time `json:"conditions,omitempty"`
	// ResumeLe : dernier passage du résumé quotidien.
	ResumeLe time.Time `json:"resumeLe,omitzero"`
}

type envoi struct {
	Etiquette string `json:"etiquette"`
	Message   string `json:"message"`
	Rappels   int    `json:"rappels,omitempty"` // dernier rappel notifié (AD-44)
	Termine   bool   `json:"termine,omitempty"`
}

type contenu struct {
	Telephones []*telephone `json:"telephones"`
}

func lireContenu(chemin string, log *slog.Logger) contenu {
	var c contenu
	data, err := os.ReadFile(chemin)
	if err == nil {
		err = json.Unmarshal(data, &c)
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Error("téléphones illisibles : fichier mis de côté, ils se réinscriront", "erreur", err)
		if err := os.Rename(chemin, chemin+".illisible"); err != nil {
			log.Error("mise de côté impossible", "erreur", err)
		}
		return contenu{}
	}
	return c
}

func ecrireContenu(chemin string, c contenu) error {
	data, err := json.Marshal(c)
	if err != nil {
		return err
	}
	return secrets.EcrireAtomique(chemin, data)
}
