package simulateur

// Zigbee2MQTT lui-même : état, équipements appairés, carte et archive.

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"slices"
	"strings"
)

const sujetPont = racine + "/bridge/"

// NonDeclare : équipement appairé qu'aucune configuration ne déclare.
const NonDeclare = "0x00158d0000000099"

const ieeeCoordinateur = "0x00212e0000000001"

// ieee : adresse fixe d'un équipement simulé, tirée de son nom.
func ieee(nom string) string {
	h := fnv.New32a()
	_, _ = h.Write([]byte(nom))
	return fmt.Sprintf("0x00158d00%08x", h.Sum32())
}

func (s *Simulateur) noms() []string {
	out := make([]string, 0, len(s.appareils))
	for nom := range s.appareils {
		out = append(out, nom)
	}
	slices.Sort(out)
	return out
}

// publierPont publie l'état et les équipements appairés. Appelé sous s.mu.
func (s *Simulateur) publierPont() {
	etat := "online"
	if s.pontArrete {
		etat = "offline"
	}
	s.client.Publish(sujetPont+"state", 0, true, fmt.Sprintf(`{"state":%q}`, etat))
	appaires := []map[string]any{
		{"ieee_address": ieeeCoordinateur, "friendly_name": "Coordinator", "type": "Coordinator"},
		{"ieee_address": NonDeclare, "friendly_name": NonDeclare, "type": "EndDevice", "model_id": "lumi.weather",
			"definition": map[string]any{"model": "WSDCGQ11LM", "vendor": "Aqara"}},
	}
	for _, nom := range s.noms() {
		appaires = append(appaires, map[string]any{"ieee_address": ieee(nom), "friendly_name": nom, "type": "Router"})
	}
	charge, _ := json.Marshal(appaires)
	s.client.Publish(sujetPont+"devices", 0, true, charge)
}

// recevoirPont traite un contrôle ou une demande adressés à Zigbee2MQTT ; faux
// si le sujet est celui d'un équipement.
func (s *Simulateur) recevoirPont(sujet string, charge []byte) bool {
	demande, estDemande := strings.CutPrefix(sujet, sujetPont+"request/")
	if !estDemande && sujet != PrefixeControle+"/bridge/controle" {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var c struct {
		Disponible  *bool  `json:"disponible"`
		Transaction string `json:"transaction"`
	}
	if err := json.Unmarshal(charge, &c); err != nil {
		s.log.Warn("message illisible", "sujet", sujet)
		return true
	}
	if !estDemande {
		if c.Disponible != nil {
			s.pontArrete = !*c.Disponible
			s.publierPont()
		}
		return true
	}
	var donnees map[string]any
	switch demande {
	case "networkmap":
		donnees = map[string]any{"type": "raw", "routes": false, "value": s.carte()}
	case "backup":
		donnees = map[string]any{"zip": archive()}
	}
	if s.pontArrete || donnees == nil {
		return true
	}
	reponse, _ := json.Marshal(map[string]any{"data": donnees, "status": "ok", "transaction": c.Transaction})
	s.client.Publish(sujetPont+"response/"+demande, 0, false, reponse)
	return true
}

// carte en étoile autour de la clé.
func (s *Simulateur) carte() map[string]any {
	noeuds := []map[string]any{{"ieeeAddr": ieeeCoordinateur, "friendlyName": "Coordinator", "type": "Coordinator"}}
	liens := []map[string]any{}
	for _, nom := range s.noms() {
		noeuds = append(noeuds, map[string]any{"ieeeAddr": ieee(nom), "friendlyName": nom, "type": "Router"})
		lqi, _ := s.appareils[nom].etat["linkquality"].(float64)
		liens = append(liens, map[string]any{
			"source": map[string]any{"ieeeAddr": ieee(nom)}, "target": map[string]any{"ieeeAddr": ieeeCoordinateur}, "lqi": int(lqi),
		})
	}
	return map[string]any{"nodes": noeuds, "links": liens}
}

// archive : un zip aux noms de fichiers de Zigbee2MQTT, en base64 dans le JSON.
func archive() []byte {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for _, nom := range []string{"configuration.yaml", "coordinator_backup.json", "database.db"} {
		if f, err := z.Create(nom); err == nil {
			_, _ = f.Write([]byte("simulé"))
		}
	}
	_ = z.Close()
	return b.Bytes()
}
