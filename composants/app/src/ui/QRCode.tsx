// QR code dessiné dans l'application : invités (E07 AD-7) et appairage (E05 AD-50).
import qrcode from 'qrcode-generator';
import { useMemo } from 'react';
import { StyleSheet, View } from 'react-native';
import Svg, { Path } from 'react-native-svg';
import { c } from '../theme';

const COTE = 288;

export function QRCode({ contenu, libelle }: Readonly<{ contenu: string; libelle: string }>) {
  const { cote, trace } = useMemo(() => {
    const qr = qrcode(0, 'L');
    qr.addData(contenu);
    qr.make();
    const n = qr.getModuleCount();
    let d = '';
    for (let y = 0; y < n; y++) for (let x = 0; x < n; x++) if (qr.isDark(y, x)) d += `M${x} ${y}h1v1h-1z`;
    return { cote: n, trace: d };
  }, [contenu]);
  return (
    <View testID="qr-code" accessibilityRole="image" accessibilityLabel={libelle} style={st.qr}>
      {/* Marge blanche de quatre modules, exigée par les appareils photo. */}
      <Svg width={COTE} height={COTE} viewBox={`-4 -4 ${cote + 8} ${cote + 8}`}>
        <Path d={trace} fill="#000000" />
      </Svg>
    </View>
  );
}

const st = StyleSheet.create({
  qr: { backgroundColor: c.blanc, borderRadius: 14, alignSelf: 'center' },
});
