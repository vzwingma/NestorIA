// Prépare la version web pour sa mise en ligne (E06 AD-18) : pose les adresses
// de l'accès distant à côté du site et n'autorise la page à appeler qu'elles.
//
//   DISTANT='{"api":"https://…","connexion":"https://…","client":"…"}' node outils/preparer-web.mjs
//
// Le site est lu et modifié dans le dossier courant : aucun chemin en argument.
import { readFileSync, writeFileSync } from 'node:fs';

/** Adresses contrôlées : elles entrent dans une règle de sécurité de la page. */
export function lire(texte) {
  const { api, connexion, client } = JSON.parse(texte);
  for (const adresse of [api, connexion]) {
    if (!/^https:\/\/[a-z0-9.-]+$|^http:\/\/localhost:\d+(\/[a-z-]+)?$/.test(adresse)) throw new Error('adresse de l’accès distant invalide');
  }
  if (!/^[A-Za-z0-9]+$/.test(client)) throw new Error('identifiant du client invalide');
  return { api, connexion, client };
}

/** S'ajoute à la règle envoyée par CloudFront (deploy/aws/distant.yaml). */
export function page(html, { api, connexion }) {
  const origines = [...new Set([api, connexion].map((a) => new URL(a).origin))].join(' ');
  const prete = html.replace('<head>', `<head>\n    <meta http-equiv="Content-Security-Policy" content="connect-src 'self' ${origines}" />`);
  if (prete === html) throw new Error('page sans en-tête');
  return prete;
}

if (import.meta.filename === process.argv[1]) {
  const distant = lire(process.env.DISTANT ?? '');
  writeFileSync('index.html', page(readFileSync('index.html', 'utf8'), distant));
  writeFileSync('acces.json', JSON.stringify(distant));
}
