// QR code d'accès provisoire (E06 AD-5) : « nestor-ia:1:<jeton> ».

const PREFIXE = 'nestor-ia:1:';
const JWT = /^[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+$/;

/** Jeton porté par le code, ou null s'il ne vient pas de NestorIA. */
export function lireCode(contenu: string): string | null {
  const texte = contenu.trim();
  // Saisi à la main : la sortie de « jeton emettre » sans « --qr » convient aussi.
  const jeton = texte.startsWith(PREFIXE) ? texte.slice(PREFIXE.length) : texte;
  return JWT.test(jeton) ? jeton : null;
}
