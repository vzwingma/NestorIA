package modele

// Clés des mesures techniques de la story 3.
const (
	MesureFreebox = "freebox" // toujours suivie par le hub
	MesurePlayer  = "player"
	MesureNas     = "nas"
	MesurePi      = "raspberry_pi" // suivie sans déclaration (AD-35)
)

// MesureDeclaree : appareil du réseau suivi, déclaré dans mesures.yaml.
type MesureDeclaree struct {
	Cle        string
	Nom        string
	NomFreebox string // nom de l'appareil dans le réseau local de la Freebox
}
