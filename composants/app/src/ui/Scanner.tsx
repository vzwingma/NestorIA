// Lecture d'un QR code avec l'appareil photo, dans l'application (E06 AD-5).
import { CameraView, useCameraPermissions } from 'expo-camera';
import { useRef, useState } from 'react';
import { View } from 'react-native';
import { Bouton } from './base';

/** Ouvre le scanner une fois l'appareil photo autorisé. */
export function useScanner(refuse: () => void) {
  const [permission, demander] = useCameraPermissions();
  const [scan, setScan] = useState(false);
  const scanner = async () => {
    const p = permission?.granted ? permission : await demander();
    if (p.granted) setScan(true);
    else refuse();
  };
  return { scan, scanner, fermer: () => setScan(false) };
}

export function Scanner({ lu, annuler }: Readonly<{ lu: (contenu: string) => void; annuler: () => void }>) {
  // Plusieurs images arrivent avant la fermeture : un code ne sert qu'une fois.
  const fait = useRef(false);
  return (
    <View style={{ flex: 1 }}>
      <CameraView style={{ flex: 1 }} barcodeScannerSettings={{ barcodeTypes: ['qr'] }}
        onBarcodeScanned={(r) => {
          if (fait.current) return;
          fait.current = true;
          lu(r.data);
        }} />
      <Bouton titre="Annuler" onPress={annuler} />
    </View>
  );
}
