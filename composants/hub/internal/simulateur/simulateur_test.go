package simulateur

import (
	"testing"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// E01-REQ-75 : un second ordre d'arrêt est ignoré.
func TestArretRepete(t *testing.T) {
	s := &Simulateur{client: mqtt.NewClient(mqtt.NewClientOptions()), arret: make(chan struct{})}
	s.Arreter()
	s.Arreter()
}
