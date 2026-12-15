# Monit Exporter

Fork maintenu de [`commercetools/monit_exporter`](https://github.com/commercetools/monit_exporter), adapté pour Go 1.27.5.

`monit_exporter` interroge l'API XML de Monit et expose l'état de supervision des services sous forme de métriques Prometheus via HTTP.

---

## Fonctionnement

À chaque requête Prometheus sur `/metrics`, l'exporteur exécute le cycle suivant :

1. Configuration (`config.toml`) : charge les paramètres au démarrage via le flag `-conf` (par défaut `./config.toml`), avec repli automatique sur les valeurs par défaut si le fichier est absent.
2. Collecte Monit (`FetchMonitStatus`) : envoie une requête HTTP `GET` vers `monit_scrape_uri` (avec authentification HTTP Basic optionnelle et option `ignore_ssl` pour les certificats auto-signés).
3. Analyse XML (`ParseMonitStatus`) : décode le flux XML retourné par Monit (avec gestion des encodages via `golang.org/x/net/html/charset`) pour extraire chaque bloc `<service>`.
4. Exposition Prometheus (`Collect`) : met à jour et publie les métriques sur `listen_address` (`localhost:9388` par défaut).

### Métriques exposées

| Métrique | Type | Labels | Description |
| :--- | :--- | :--- | :--- |
| `monit_exporter_up` | Gauge | — | `1` si la collecte et le parsing XML Monit ont réussi, `0` sinon |
| `monit_exporter_service_check` | Gauge | `check_name`, `type`, `monitored` | Code `<status>` numérique du service Monit |

Types de services Monit pris en charge (`type`) : `filesystem` (0), `directory` (1), `file` (2), `program with pidfile` (3), `remote host` (4), `system` (5), `fifo` (6), `program with path` (7), `network` (8).

---

## Ce que je modifie pour que ça fonctionne (Go 1.27.5)

Voici les changements appliqués au projet d'origine pour assurer la compilation, la stabilité d'exécution et les tests sous Go 1.27.5 :

 Modules et version Go (`go.mod`, `go.sum`) :
   Alignement de la version Go sur `1.27.5` et exécution de `go mod tidy` pour mettre à jour et vérifier les dépendances (`prometheus/client_golang`, `sirupsen/logrus`, `spf13/viper`, `golang.org/x/net`).
 Corrections dans `monit_exporter.go` :
   Remplacement de `io/ioutil` : remplacement de `ioutil.ReadAll` (déprécié) par `io.ReadAll(resp.Body)` et placement de `defer resp.Body.Close()` immédiatement après vérification de `err` sur `client.Do(req)`.
   Sécurisation de `FetchMonitStatus` : retour immédiat d'une erreur si `http.NewRequest` échoue (évite un déréférencement de `req` `nil` sur `SetBasicAuth`), retour d'une erreur au lieu d'un `log.Fatal` si la lecture du corps échoue, et ajout d'un `Timeout` sur `http.Client` pour éviter qu'un Monit bloqué ne fige le scrape.
   Gestion des types de services inconnus (`scrape`) : vérification de l'existence de `service.Type` dans `serviceTypes` avec un libellé de repli (ex. `unknown`) si Monit renvoie un code non listé.
 Ajout des tests unitaires (`monit_exporter_test.go`) :
   Ajout de tests couvrant `ParseMonitStatus` (y compris l'encodage XML), un scrape HTTP complet via `httptest` avec Basic Auth et vérification des métriques Prometheus, ainsi que la mise à `0` de `monit_exporter_up` en cas d'erreur réseau.
 Nettoyage Git (`.gitignore`) :
   Retrait du binaire compilé `monit_exporter` du suivi Git et ajout de `monit_exporter` dans `.gitignore` afin de ne versionner que le code source.

---

## Prérequis et compilation (Go 1.27.5)

 Go : version `1.27.5` (ou supérieure dans la branche 1.27)
 Monit : serveur HTTP Monit actif (par défaut sur `http://localhost:2812`)

### Installation et build depuis ce fork

```bash
git clone [https://github.com/](https://github.com/)<VOTRE_COMPTE>/monit_exporter.git
cd monit_exporter

# Synchronisation des modules Go 1.27.5
go mod tidy

# Exécution des tests unitaires
go test -v ./...

# Compilation du binaire
go build -o monit_exporter .
