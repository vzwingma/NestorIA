package faux

// Données fixes du faux deCONZ, écrites d'après la documentation de l'API
// REST deCONZ (https://dresden-elektronik.github.io/deconz-rest-doc/) pour
// les équipements deconz de tests/config/ ; à caler sur un relevé
// GET /lights et GET /sensors du Pi (docs/exploitation/deploiement.md).
//
//	lights  1  lumière variable, déclarée            00:17:88:01:00:00:00:01-0b
//	lights  2  prise, déclarée                       54:ef:44:10:00:00:00:02-01
//	lights  3  lumière non déclarée (hors inventaire) 00:17:88:01:00:00:00:06-0b
//	lights  4  la passerelle (Configuration tool), ignorée
//	sensors 1  température  ┐
//	sensors 2  humidité     ├ capteur climat déclaré 00:15:8d:00:00:00:00:03-01
//	sensors 3  pression     ┘ (ignorée, E01-REQ-52)
//	sensors 4  ouverture, déclarée                   00:15:8d:00:00:00:00:04-01
//	sensors 5  interrupteur non déclaré (hors inventaire) 00:15:8d:00:00:00:00:05-01
//	sensors 6  pression seule non déclarée, ignorée  00:15:8d:00:00:00:00:07-01
//	sensors 7  Daylight (capteur virtuel), ignoré

const lumieresJSON = `{
  "1": {
    "etag": "0b3c6f2a1d5e4f60718293a4b5c6d7e8", "hascolor": true, "lastannounced": null,
    "lastseen": "2026-12-19T10:00Z", "manufacturername": "Signify Netherlands B.V.",
    "modelid": "LCT015", "name": "Lumière deCONZ du salon", "swversion": "1.50.2_r30933",
    "type": "Extended color light", "uniqueid": "00:17:88:01:00:00:00:01-0b",
    "state": { "alert": "none", "bri": 102, "colormode": "ct", "ct": 366, "effect": "none", "on": false, "reachable": true }
  },
  "2": {
    "etag": "1c4d7f3b2e6f5071829304b5c6d7e8f9", "hascolor": false, "lastannounced": null,
    "lastseen": "2026-12-19T10:00Z", "manufacturername": "_TZ3000_okaz9tjs",
    "modelid": "TS011F", "name": "Prise deCONZ du salon", "swversion": "0122052017",
    "type": "On/Off plug-in unit", "uniqueid": "54:ef:44:10:00:00:00:02-01",
    "state": { "alert": "none", "on": false, "reachable": true }
  },
  "3": {
    "etag": "2d5e8f4c3f7f6182930415c6d7e8f9a0", "hascolor": false, "lastannounced": null,
    "lastseen": "2026-12-19T10:00Z", "manufacturername": "Signify Netherlands B.V.",
    "modelid": "LWB010", "name": "Lampe inconnue", "swversion": "1.50.2_r30933",
    "type": "Dimmable light", "uniqueid": "00:17:88:01:00:00:00:06-0b",
    "state": { "alert": "none", "bri": 254, "on": false, "reachable": true }
  },
  "4": {
    "etag": "3e6f9a5d4a8a7293a41526d7e8f9a0b1", "hascolor": false, "lastannounced": null,
    "lastseen": "2026-12-19T10:00Z", "manufacturername": "dresden elektronik",
    "modelid": "ConBee III", "name": "Configuration tool 1", "swversion": "0x26520700",
    "type": "Configuration tool", "uniqueid": "00:21:2e:ff:ff:00:00:00-01",
    "state": { "reachable": true }
  }
}`

const capteursJSON = `{
  "1": {
    "config": { "battery": 90, "offset": 0, "on": true, "reachable": true },
    "ep": 1, "etag": "4f7a0b6e5b9b83a4b52637e8f9a0b1c2", "lastseen": "2026-12-19T10:00Z",
    "manufacturername": "LUMI", "modelid": "lumi.weather", "name": "TH salon",
    "state": { "lastupdated": "2026-12-19T10:00:00.000", "temperature": 2150 },
    "swversion": "3000-0001", "type": "ZHATemperature", "uniqueid": "00:15:8d:00:00:00:00:03-01-0402"
  },
  "2": {
    "config": { "battery": 90, "offset": 0, "on": true, "reachable": true },
    "ep": 1, "etag": "5a8b1c7f6cac94b5c63748f9a0b1c2d3", "lastseen": "2026-12-19T10:00Z",
    "manufacturername": "LUMI", "modelid": "lumi.weather", "name": "TH salon",
    "state": { "humidity": 4800, "lastupdated": "2026-12-19T10:00:00.000" },
    "swversion": "3000-0001", "type": "ZHAHumidity", "uniqueid": "00:15:8d:00:00:00:00:03-01-0405"
  },
  "3": {
    "config": { "battery": 90, "on": true, "reachable": true },
    "ep": 1, "etag": "6b9c2d8a7dbda5c6d74859a0b1c2d3e4", "lastseen": "2026-12-19T10:00Z",
    "manufacturername": "LUMI", "modelid": "lumi.weather", "name": "TH salon",
    "state": { "lastupdated": "2026-12-19T10:00:00.000", "pressure": 1013 },
    "swversion": "3000-0001", "type": "ZHAPressure", "uniqueid": "00:15:8d:00:00:00:00:03-01-0403"
  },
  "4": {
    "config": { "battery": 95, "on": true, "reachable": true, "temperature": 2100 },
    "ep": 1, "etag": "7cad3e9b8eceb6d7e8596ab1c2d3e4f5", "lastseen": "2026-12-19T10:00Z",
    "manufacturername": "LUMI", "modelid": "lumi.sensor_magnet.aq2", "name": "Porte-fenêtre salon",
    "state": { "lastupdated": "2026-12-19T10:00:00.000", "open": false },
    "swversion": "20161128", "type": "ZHAOpenClose", "uniqueid": "00:15:8d:00:00:00:00:04-01-0006"
  },
  "5": {
    "config": { "battery": 100, "group": "", "on": true, "reachable": true },
    "ep": 1, "etag": "8dbe4fac9fdfc7e8f96a7bc2d3e4f5a6", "lastseen": "2026-12-19T10:00Z",
    "manufacturername": "LUMI", "modelid": "lumi.remote.b1acn01", "name": "Interrupteur inconnu",
    "state": { "buttonevent": 1002, "lastupdated": "2026-12-19T10:00:00.000" },
    "swversion": "20170518", "type": "ZHASwitch", "uniqueid": "00:15:8d:00:00:00:00:05-01-0012"
  },
  "6": {
    "config": { "battery": 80, "on": true, "reachable": true },
    "ep": 1, "etag": "9ecf5abdaae0d8f9a07b8cd3e4f5a6b7", "lastseen": "2026-12-19T10:00Z",
    "manufacturername": "LUMI", "modelid": "lumi.weather", "name": "Pression inconnue",
    "state": { "lastupdated": "2026-12-19T10:00:00.000", "pressure": 1009 },
    "swversion": "3000-0001", "type": "ZHAPressure", "uniqueid": "00:15:8d:00:00:00:00:07-01-0403"
  },
  "7": {
    "config": { "configured": true, "on": true, "sunriseoffset": 30, "sunsetoffset": -30 },
    "etag": "a0d06bcebbf1e90ab18c9de4f5a6b7c8", "manufacturername": "Philips",
    "modelid": "PHDL00", "name": "Daylight", "swversion": "1.0",
    "state": { "dark": false, "daylight": true, "lastupdated": "2026-12-19T10:00:00", "status": 170 },
    "type": "Daylight"
  }
}`

// topologieJSON : liens orientés tels que les rend GET /topology, entre le
// coordinateur (bridgeid), les ressources déclarées et un nœud hors inventaire.
const topologieJSON = `{ "links": [
  { "source": "00:17:88:01:00:00:00:01", "target": "00:21:2e:ff:ff:00:00:00", "lqi": 187, "relation": "parent", "depth": 0, "lastupdated": "2026-12-22T03:00:00Z" },
  { "source": "00:21:2e:ff:ff:00:00:00", "target": "00:17:88:01:00:00:00:01", "lqi": 201 },
  { "source": "54:ef:44:10:00:00:00:02", "target": "00:17:88:01:00:00:00:01", "lqi": 164, "relation": "sibling", "depth": 1, "lastupdated": "2026-12-22T03:00:00Z" },
  { "source": "00:15:8d:00:00:00:00:03", "target": "00:17:88:01:00:00:00:01", "lqi": 142 },
  { "source": "00:15:8d:00:00:00:00:04", "target": "54:ef:44:10:00:00:00:02", "lqi": 118 },
  { "source": "00:15:8d:00:00:00:00:05", "target": "00:21:2e:ff:ff:00:00:00", "lqi": 130 }
] }`
