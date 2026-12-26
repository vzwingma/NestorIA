// Connexion Google par Cognito : code d'autorisation avec PKCE, renouvellement
// et déconnexion (E06 AD-17, E05 AD-18). Le jeton d'accès reste en mémoire.
import { AuthRequest, exchangeCodeAsync, refreshAsync, revokeAsync, TokenError, type TokenResponse } from 'expo-auth-session';
import type { Cause, Distant } from '../domaine/acces';
import { ouvrir, RETOUR, retourDePage, type Demande } from './navigateur';
import * as stockage from './stockage';

export type Resultat = 'ok' | 'annulee' | 'compte_inconnu' | 'echec';

// Renouvelé un peu avant sa fin : un refus de la passerelle n'est pas lisible
// par une page web.
const MARGE_S = 120;

let acces: TokenResponse | null = null;
let renouvellement: Promise<Acces> | null = null;
// Change à chaque déconnexion : un renouvellement en cours est alors jeté.
let session = 0;

// Au-delà, l'appel n'attend plus : une commande ne part pas longtemps après l'appui.
const ATTENTE = 5000;

/** Jeton d'accès, ou la raison de son absence. */
export type Acces = { jeton: string; motif?: undefined } | { motif: Extract<Cause, 'google_requis' | 'sans_reseau' | 'connexion_indisponible'> };

const adresses = (d: Distant) => ({
  authorizationEndpoint: `${d.connexion}/oauth2/authorize`,
  tokenEndpoint: `${d.connexion}/oauth2/token`,
  revocationEndpoint: `${d.connexion}/oauth2/revoke`,
});

const requete = (d: Distant, state?: string) =>
  new AuthRequest({
    clientId: d.client,
    redirectUri: RETOUR,
    scopes: ['openid', 'email', 'nestor-ia/commander'],
    usePKCE: true,
    state,
    // Droit vers Google, sans la page intermédiaire de Cognito.
    extraParams: { identity_provider: 'Google' },
  });

/** Adresse portée par le jeton d'identité ; rien n'en est déduit côté droits. */
export function lireCourriel(jetonIdentite: string | undefined): string | null {
  const corps = jetonIdentite?.split('.')[1];
  if (!corps) return null;
  try {
    const { email } = JSON.parse(atob(corps.replaceAll('-', '+').replaceAll('_', '/'))) as { email?: unknown };
    return typeof email === 'string' ? email : null;
  } catch {
    return null;
  }
}

async function garder(reponse: TokenResponse): Promise<void> {
  acces = reponse;
  if (reponse.refreshToken) await stockage.garderSecret('google', reponse.refreshToken);
  const courriel = lireCourriel(reponse.idToken);
  if (courriel) await stockage.garderSecret('courriel', courriel);
}

async function terminer(d: Distant, url: string, demande: Demande): Promise<Resultat> {
  const retour = requete(d, demande.state).parseReturnUrl(url);
  if (retour.type !== 'success') {
    // Le portier de l'annuaire refuse un compte non rattaché (E05 AD-14).
    const detail = retour.type === 'error' ? `${retour.params.error_description ?? ''}` : '';
    return detail.includes('PreSignUp') ? 'compte_inconnu' : 'echec';
  }
  try {
    await garder(
      await exchangeCodeAsync(
        { clientId: d.client, code: retour.params.code, redirectUri: RETOUR, extraParams: { code_verifier: demande.codeVerifier } },
        adresses(d),
      ),
    );
    return 'ok';
  } catch {
    return 'echec';
  }
}

export async function connecter(d: Distant): Promise<Resultat> {
  const r = requete(d);
  const url = await r.makeAuthUrlAsync(adresses(d));
  const demande = { state: r.state, codeVerifier: r.codeVerifier ?? '' };
  const retour = await ouvrir(url, demande);
  return retour ? terminer(d, retour, demande) : 'annulee';
}

/** Sur le web, la suite d'une connexion après le rechargement de la page. */
export async function reprendre(d: Distant): Promise<Resultat | null> {
  const r = retourDePage();
  return r ? terminer(d, r.url, r.demande) : null;
}

export async function jetonAcces(d: Distant): Promise<Acces> {
  if (acces?.expiresIn && Date.now() / 1000 < acces.issuedAt + acces.expiresIn - MARGE_S) return { jeton: acces.accessToken };
  // Un seul renouvellement à la fois : le jeton précédent ne sert qu'une fois.
  renouvellement ??= renouveler(d).finally(() => {
    renouvellement = null;
  });
  let minuterie: ReturnType<typeof setTimeout> | undefined;
  const attente = new Promise<Acces>((fin) => {
    minuterie = setTimeout(() => fin({ motif: 'connexion_indisponible' }), ATTENTE);
  });
  return Promise.race([renouvellement, attente]).finally(() => clearTimeout(minuterie));
}

async function renouveler(d: Distant): Promise<Acces> {
  const debut = session;
  // Relu à chaque fois : un autre onglet a pu le remplacer.
  const refreshToken = await stockage.lireSecret('google');
  if (!refreshToken) return { motif: 'google_requis' };
  try {
    const reponse = await refreshAsync({ clientId: d.client, refreshToken }, adresses(d));
    if (debut !== session) {
      await revoquer(d, reponse.refreshToken);
      return { motif: 'google_requis' };
    }
    await garder(reponse);
    return { jeton: reponse.accessToken };
  } catch (error_) {
    if (debut !== session) return { motif: 'google_requis' };
    if (!(error_ instanceof TokenError)) return { motif: error_ instanceof SyntaxError ? 'connexion_indisponible' : 'sans_reseau' };
    if (error_.code !== 'invalid_grant') return { motif: 'connexion_indisponible' };
    acces = null;
    await oublierCompte();
    return { motif: 'google_requis' };
  }
}

async function oublierCompte(): Promise<void> {
  await stockage.effacerSecret('google');
  await stockage.effacerSecret('courriel');
}

/** Après un refus de la passerelle, le prochain appel renouvelle le jeton. */
export function oublierAcces(): void {
  acces = null;
}

/** Sans réseau, le jeton déjà effacé d'ici expire seul en 30 jours au plus. */
async function revoquer(d: Distant, token?: string | null): Promise<void> {
  if (token) await revokeAsync({ clientId: d.client, token }, adresses(d)).catch(() => undefined);
}

/** Révoque et efface, sans quitter la page. */
export async function oublier(d: Distant): Promise<void> {
  session++;
  acces = null;
  const token = await stockage.lireSecret('google');
  await oublierCompte();
  await revoquer(d, token);
}

/** Révoque, efface, puis ferme la session de la page de connexion. */
export async function deconnecter(d: Distant): Promise<void> {
  await oublier(d);
  const suite = new URLSearchParams({ client_id: d.client, logout_uri: RETOUR });
  await ouvrir(`${d.connexion}/logout?${suite}`);
}
