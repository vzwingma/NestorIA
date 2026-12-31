// Appairage d'un téléphone (E05 AD-50 à AD-55, E06-REQ-26, 36, 37) : codes,
// type de jeton, renouvellement et phrases.

import { phraseDeRefus } from './refus.ts';

/** « nestor-ia:1: » : accès provisoire ; « nestor-ia:2: » : code d'appairage. */
const PREFIXES = { 'nestor-ia:1:': 'jeton', 'nestor-ia:2:': 'appairage' } as const;
const JWT = /^[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+$/;

export interface Code {
  /** « jeton » : accès à garder tel quel ; « appairage » : code à échanger. */
  genre: 'jeton' | 'appairage';
  valeur: string;
}

/** Type annoncé par un jeton, sans rien vérifier : le hub, lui, vérifie. */
export function typeDeJeton(jeton: string): string {
  try {
    const corps = jeton.split('.')[1] ?? '';
    const { typ } = JSON.parse(atob(corps.replaceAll('-', '+').replaceAll('_', '/'))) as { typ?: unknown };
    return typeof typ === 'string' ? typ : '';
  } catch {
    return '';
  }
}

/** Identifiant au registre du hub, porté par le jeton d'un téléphone (E05 AD-51). */
export function appareilDeJeton(jeton: string): string | null {
  try {
    const corps = jeton.split('.')[1] ?? '';
    const { app } = JSON.parse(atob(corps.replaceAll('-', '+').replaceAll('_', '/'))) as { app?: unknown };
    return estTelephone(jeton) && typeof app === 'string' ? app : null;
  } catch {
    return null;
  }
}

/** Jeton d'un téléphone appairé : il ne part qu'en HTTPS (E05 AD-51). */
export const estTelephone = (jeton: string) => typeDeJeton(jeton) === 'telephone';

/** Ce que porte le code, ou null s'il ne vient pas de NestorIA. Saisi à la main,
 *  sans préfixe, le type du jeton le dit. */
export function lireCode(contenu: string): Code | null {
  const texte = contenu.trim();
  const prefixe = (Object.keys(PREFIXES) as (keyof typeof PREFIXES)[]).find((p) => texte.startsWith(p));
  const valeur = prefixe ? texte.slice(prefixe.length) : texte;
  if (!JWT.test(valeur)) return null;
  if (prefixe) return { genre: PREFIXES[prefixe], valeur };
  return { genre: typeDeJeton(valeur) === 'appairage' ? 'appairage' : 'jeton', valeur };
}

/** Contenu du QR code d'appairage (E06 AD-6) : sans adresse. */
export const contenuDuCode = (code: string) => `nestor-ia:2:${code}`;

/** Une base selon le type du jeton ; null : ce jeton ne doit pas partir. */
export function baseDuJeton(jeton: string, http: string, https: string): string | null {
  if (!estTelephone(jeton)) return http;
  return https.startsWith('https://') ? https : null;
}

const UN_JOUR = 24 * 3_600_000;

/** Le renouvellement est demandé une fois par jour au plus (E05 AD-52). */
export const aDemander = (dernier: number | null, maintenant: number) =>
  dernier === null || maintenant < dernier || maintenant - dernier >= UN_JOUR;

/** Modèle donné par le téléphone, 40 caractères au plus. */
export const nomDeModele = (modele: unknown) => (typeof modele === 'string' ? Array.from(modele.trim()).slice(0, 40).join('') : '');

export const PHRASE_SANS_AUTORITE =
  "Cette version de l'application ne sait pas appairer : elle est à reconstruire avec l'autorité de la maison.";
export const PHRASE_HORS_WIFI = 'Connectez ce téléphone au Wi-Fi de la maison, puis réessayez.';
export const PHRASE_CERTIFICAT =
  "La connexion sécurisée à la maison a échoué : le certificat du hub n'est pas reconnu. L'application est peut-être à reconstruire avec l'autorité de la maison.";

type Reponse = { statut: number; corps: { motif?: string } } | null;

/** Pourquoi le code n'a pas été échangé. */
export function echecDAppairage(r: Reponse): string {
  if (!r) return "La maison n'a pas répondu. Le code a peut-être servi : demandez-en un nouveau.";
  if (r.corps.motif === 'code_invalide') return "Ce code a déjà servi ou n'est plus valable. Demandez-en un nouveau.";
  return phraseDeRefus(r.statut, r.corps.motif) ?? "L'appairage n'a pas abouti.";
}

/** Pourquoi le compte Google n'a pas été associé ; l'accès à la maison reste. */
export function echecDAssociation(r: Reponse): string {
  switch (r?.corps.motif) {
    case 'code_invalide':
      return "La demande d'association a expiré. Recommencez.";
    case 'compte_deja_rattache':
      return "Ce compte Google est déjà celui d'une personne de la maison.";
    case 'role_insuffisant':
      return "Ce profil n'associe pas de compte Google.";
    case 'horloge_non_synchronisee':
      return "Le hub n'est pas à l'heure : réessayez plus tard.";
    case 'hub_injoignable':
      return "La maison n'est pas connectée à internet. Réessayez plus tard.";
    default:
      return "L'association n'a pas abouti. L'accès à la maison reste actif.";
  }
}

type Personne = { id?: string; alias?: string; courriel?: string };

/** Nom montré d'une personne : son adresse Google si le hub la connaît, sinon
 *  l'alias de son profil (E05 AD-83). */
export const nomDuProfil = (p: Personne | undefined) => p?.courriel ?? p?.alias ?? 'Sans alias';

/** Adultes sans téléphone reconnu : tant qu'il y en a, la maison n'est jamais
 *  « Absents » (E05 AD-82). La tablette est partagée : elle ne compte pas. */
export const sansTelephoneReconnu = (profils: Personne[], appareils: { profilId?: string; reconnu?: boolean }[]) =>
  profils.filter((p) => p.alias !== 'tablette' && !appareils.some((a) => a.reconnu && a.profilId === p.id)).map(nomDuProfil);
