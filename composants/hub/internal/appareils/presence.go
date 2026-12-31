package appareils

// Téléphones de la présence (E05 AD-80 à AD-82) : ceux qui sont appairés. De
// leur adresse MAC, lue dans la Freebox, le registre ne garde qu'une empreinte
// à clé ; l'adresse ne va ni dans un fichier, ni dans les logs.

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net"
	"net/netip"
	"slices"
	"strings"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/secrets"
)

const (
	// SujetTablette : sujet du profil de la tablette (config/profils.yaml),
	// partagée : ni compte Google, ni présence.
	SujetTablette = "tablette"

	// etiquetteEmpreinte sépare la clé des empreintes de la clé de chiffrement.
	etiquetteEmpreinte = "nestor-ia:presence:telephone:v1"
	// essaiEmpreinte : au plus une lecture de la Freebox par minute et par
	// téléphone.
	essaiEmpreinte = time.Minute
	// delaiAdresse d'une lecture de la Freebox.
	delaiAdresse = 10 * time.Second
)

// CleEmpreinte dérive de la clé de chiffrement la clé des empreintes ; nil sans
// clé de chiffrement.
func CleEmpreinte(cle secrets.Cle) []byte {
	if len(cle) == 0 {
		return nil
	}
	h := hmac.New(sha256.New, cle)
	_, _ = h.Write([]byte(etiquetteEmpreinte))
	return h.Sum(nil)
}

// marque de la clé, en tête de chaque empreinte : après un changement de clé,
// les anciennes ne comptent plus et sont relevées de nouveau.
func (r *Registre) marque() string {
	h := hmac.New(sha256.New, r.o.CleEmpreinte)
	_, _ = h.Write([]byte("marque"))
	return hex.EncodeToString(h.Sum(nil)[:4]) + ":"
}

// Reconnu : l'appareil a une empreinte prise avec la clé actuelle.
func (r *Registre) Reconnu(a Appareil) bool {
	return len(r.o.CleEmpreinte) > 0 && strings.HasPrefix(a.Empreinte, r.marque())
}

// Empreinte d'une adresse MAC, quelle que soit son écriture ; vide sans clé ou
// si l'adresse est illisible.
func (r *Registre) Empreinte(adresse string) string {
	mac, err := net.ParseMAC(adresse)
	if err != nil || len(r.o.CleEmpreinte) == 0 {
		return ""
	}
	h := hmac.New(sha256.New, r.o.CleEmpreinte)
	_, _ = h.Write([]byte(mac.String()))
	return r.marque() + hex.EncodeToString(h.Sum(nil))
}

// Relever prend l'empreinte du téléphone id, qui vient d'envoyer une requête
// depuis ip : au plus une fois par jour, et tant qu'aucune n'est connue à
// chaque requête, mais au plus une fois par minute (AD-81). La lecture de la
// Freebox se fait à part : la requête n'attend pas.
func (r *Registre) Relever(id string, ip netip.Addr) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.ferme || r.o.Adresses == nil || len(r.o.CleEmpreinte) == 0 || !ip.IsValid() {
		return
	}
	t := r.maintenant()
	n := indice(r.l, id)
	if n < 0 || !compte(r.l[n], t) || r.l[n].Sujet == SujetTablette {
		return
	}
	if a := r.l[n]; r.Reconnu(a) && t.Sub(a.ReleveLe) < jour {
		return
	}
	essai := r.o.Maintenant()
	if dernier, ok := r.essais[id]; ok && essai.Sub(dernier) < essaiEmpreinte {
		return
	}
	if r.essais == nil {
		r.essais = map[string]time.Time{}
	}
	r.essais[id] = essai
	r.releves.Add(1)
	go func() {
		defer r.releves.Done()
		r.noterEmpreinte(id, ip.Unmap().WithZone(""))
	}()
}

func (r *Registre) noterEmpreinte(id string, ip netip.Addr) {
	ctx, annuler := context.WithTimeout(context.Background(), delaiAdresse)
	defer annuler()
	mac, err := r.o.Adresses(ctx, ip)
	if err != nil {
		r.o.Log.Warn("téléphone non reconnu pour la présence", "appareil", id, "erreur", err)
		return
	}
	empreinte := r.Empreinte(mac.String())
	r.mu.Lock()
	defer r.mu.Unlock()
	l := slices.Clone(r.l)
	n := indice(l, id)
	if n < 0 || empreinte == "" {
		return
	}
	nouvelle := l[n].Empreinte != empreinte
	l[n].Empreinte, l[n].ReleveLe = empreinte, r.maintenant()
	if err := r.ecrire(l); err != nil {
		r.o.Log.Error("appareils non enregistrés", "erreur", err)
		return
	}
	if nouvelle {
		r.o.Log.Info("téléphone reconnu pour la présence", "appareil", id)
	}
}

// compte : relié, ni expiré ni révoqué.
func compte(a Appareil, t time.Time) bool {
	return a.EtatA(t) == Relie && a.RevoqueLe.IsZero()
}

// Telephones rend les empreintes des téléphones comptés des personnes adultes,
// sans doublon, et dit si chacune en a au moins une (AD-80, AD-82).
func (r *Registre) Telephones(adultes []string) ([]string, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	t := r.maintenant()
	empreintes := []string{}
	reconnus := map[string]bool{}
	for _, a := range r.l {
		if !r.Reconnu(a) || !compte(a, t) || a.Sujet == SujetTablette || !slices.Contains(adultes, a.Sujet) {
			continue
		}
		reconnus[a.Sujet] = true
		if !slices.Contains(empreintes, a.Empreinte) {
			empreintes = append(empreintes, a.Empreinte)
		}
	}
	tous := len(adultes) > 0 && !slices.ContainsFunc(adultes, func(s string) bool { return !reconnus[s] })
	return empreintes, tous
}

// Fermer attend les relevés en cours ; aucun autre ne part ensuite.
func (r *Registre) Fermer() {
	r.mu.Lock()
	r.ferme = true
	r.mu.Unlock()
	r.releves.Wait()
}
