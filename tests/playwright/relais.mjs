// Sert la version web de l'application et relaie « /api » vers le hub, pour les
// parcours de test seulement (E06 AD-8) : le hub n'autorise aucune autre origine.
import { createReadStream, existsSync, statSync } from 'node:fs';
import { createServer, request } from 'node:http';
import { extname, join, normalize } from 'node:path';

const site = join(import.meta.dirname, '../../composants/app/dist');
const hub = new URL(process.env.NESTOR_IA_URL ?? 'http://localhost:8080');
const types = { '.html': 'text/html', '.js': 'text/javascript', '.json': 'application/json', '.png': 'image/png', '.ttf': 'font/ttf', '.ico': 'image/x-icon' };

createServer((req, res) => {
  if (req.url.startsWith('/api/')) {
    const amont = request({ hostname: hub.hostname, port: hub.port, path: req.url, method: req.method, headers: req.headers }, (r) => {
      res.writeHead(r.statusCode, r.headers);
      r.pipe(res);
    });
    amont.on('error', () => res.destroy());
    req.pipe(amont);
    return;
  }
  const chemin = normalize(decodeURIComponent(new URL(req.url, 'http://x').pathname));
  let fichier = join(site, chemin);
  if (!fichier.startsWith(site) || !existsSync(fichier) || !statSync(fichier).isFile()) fichier = join(site, 'index.html');
  res.writeHead(200, { 'Content-Type': types[extname(fichier)] ?? 'application/octet-stream' });
  createReadStream(fichier).pipe(res);
}).listen(Number(process.env.NESTOR_IA_RELAIS_PORT ?? 4173));
