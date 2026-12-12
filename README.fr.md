# Plateforme de Dispatch pour Autobus Scolaires & Suite Mobile pour Flotte

<p align="center">
  <strong><a href="README.md">English</a></strong> |
  <strong>Français</strong> |
  <strong><a href="README.zh-CN.md">简体中文</a></strong>
</p>

---

Une solution complète, moderne et open-source de régulation de flotte, de planification et de suivi en direct des autobus scolaires, spécialement dimensionnée pour les **petites et moyennes entreprises de transport scolaire**.

### 🎯 Échelle d'Exploitation & Capacité
- **Tournées de dispatch quotidiennes** : $< 2,000$ tournées / jour
- **Effectifs chauffeurs & collaborateurs** : $< 1,000$ membres
- **Proposition de valeur** : Numérisation clé en main des opérations avec un coût d'infrastructure quasi nul en période creuse, déploiement rapide et mise à l'échelle sans serveur.

---

## 🎬 Vidéo de Présentation du Produit

<p align="center">
  <img src="docs/media/intro-demo.gif" alt="School Bus Dispatch Platform — Morning Dispatch Storyline Demo" width="100%" />
</p>

<p align="center">
  <a href="docs/media/intro-demo.mp4"><strong>▶ Voir la Vidéo HD Complète avec Audio (1280×720 MP4)</strong></a>
</p>

### 🔄 Démonstration Animée du Flux Congés & Remplacements (3 Scénarios)
*Aperçu en direct de l’interaction **Driver App (`Company Office Chat`) ↔ Console Web (`Approver AI Agent`)** : (1) Remplaçant désigné + détection de conflit (`Option B`), (2) Diffusion automatique AM/PM (`<= 2 jours`), et (3) Traitement manuel (publication ou assignation directe). Également disponible en mode interactif dans l’application Web via **Time Off Requests → Workflow Demo**.*

<p align="center">
  <img src="docs/media/timeoff-workflow-demo.gif" alt="Démonstration Animée du Flux Congés & Remplacements (3 Scénarios)" width="100%" />
</p>

<details>
<summary><strong>📊 Machine à États du Cycle de Vie des Congés (Diagramme Mermaid)</strong></summary>

```mermaid
flowchart TD
  Start(["Le chauffeur soumet un congé\n(Office Chat ou Formulaire)"]) --> Check["L'IA détecte le circuit & quarts AM/PM\n+ Aperçu confirmé"]
  Check --> Branch{"Remplaçant, Durée & Préavis ?"}

  Branch -- "Remplaçant désigné\n(Vérif. conflit & CDL)" --> PeerWait["awaiting_peer_confirm\n(Option B : Carte envoyée au pair)"]
  PeerWait -- "Le pair accepte\n(Pré-verrouille TemporaryAssignment)" --> PreApproved["pre_approved\nDélai : min(now+24h, départ-2h)"]
  PeerWait -- "Le pair refuse (<= 2 jours)" --> Seeking
  PeerWait -- "Le pair refuse (> 2 jours)" --> ManualPending

  Branch -- "Sans remplaçant & <= 2 jours\n& <= Seuil lointain (90j)" --> Seeking["seeking_coverage\n(Découpage auto AM / PM diffusé)"]
  Seeking -- "0 quart pourvu" --> Unclaimed["Alerte Étape 2 :\nBroadcasted · No Applicants"]
  Unclaimed --> ClaimSlot["Un chauffeur réclame le quart\n(Conflit & CDL vérifiés)"]
  Seeking --> ClaimSlot
  ClaimSlot -- "Couverture partielle (1/2)" --> Seeking
  ClaimSlot -- "Tous pourvus (> Fenêtre auto)" --> PreApproved
  ClaimSlot -- "Tous pourvus (<= 14j avant congé)" --> Approved

  Branch -- "> Seuil lointain (90j / 3 mois)\nou > 2 jours Manuel" --> ManualPending["pending\n(Approbation manuelle RH requise)"]
  ManualPending -- "Entre dans la fenêtre auto\n(<= 14j / 2 sem. avant départ)" --> Seeking
  ManualPending -- "Le répartiteur publie l'ouverture\nou assigne un remplaçant" --> Assigned["Remplaçant assigné\n(Prêt pour décision RH)"]

  ManualPending -- "Approbateur clique Hold On" --> OnHold["on_hold (Suspendu)\nBloque recherche & approbation auto"]
  Seeking -- "Approbateur clique Hold On" --> OnHold
  PreApproved -- "Approbateur clique Hold On" --> OnHold
  OnHold -- "Approbateur clique Release Hold" --> ManualPending

  PreApproved -- "Aucune intervention avant échéance\n(Validation auto 24h)" --> Approved["approved\n(Approuvé final)"]
  PreApproved -- "L'approbateur clique Approuver\ndans l'Agent IA" --> Approved
  PreApproved -- "L'approbateur clique Refuser" --> Rejected["rejected"]
  Assigned -- "RH approuvent" --> Approved
  Assigned -- "RH refusent" --> Rejected
  ManualPending -- "RH approuvent / refusent" --> Approved

  Approved --> Trajectory["Ajoute une trace [Work Trajectory]\ndans l'Agent Web & notifie le chauffeur"]
  Rejected --> Trajectory
```

</details>

### 💳 Démonstration Animée du Flux Remboursements & Moteur de Politiques (3 Scénarios)
*Aperçu en direct **Driver App ↔ Console Web Remboursements** : (1) Pré-approbation auto avec SLA configurable, (2) Révision manuelle & dépassement de plafond, et (3) Assistant IA Politiques (`Policies & Limits`). Également interactif dans l’application Web via **Expense Reimbursements → Workflow Demo**.*

<p align="center">
  <img src="docs/media/expense-workflow-demo.gif" alt="Démonstration Animée du Flux Remboursements & Politiques IA (3 Scénarios)" width="100%" />
</p>

<details>
<summary><strong>📊 Cycle de Vie des Remboursements & Moteur de Politiques (Diagramme Mermaid)</strong></summary>

```mermaid
flowchart TD
  Start(["Le chauffeur soumet une demande\n(Catégorie unique + 1+ reçus)"]) --> SingleCheck{"Catégorie unique\n& montant valide ?"}
  SingleCheck -- "Catégories mixtes" --> RejectSubmit["Rejeté (400)\nCatégorie unique imposée"]
  SingleCheck -- "Valide" --> Eval["ExpensePolicyEvaluator\n(Période bi-hebdo partagée, plafonds, reçus & preuves)"]

  Eval --> AutoCheck{"autoPreApprove == true\n& Dans les plafonds\n& Reçu joint\n& Sans preuve requise ?"}

  AutoCheck -- "Oui (ex. Lavage bus, Lave-glace)" --> PreApp["pre_approved (Pré-approuvé)\nIsolé de la Paie · Délai : now + Jours SLA"]
  AutoCheck -- "Non (ex. Road Test / Dépassement)" --> Pending["pending (Onglet par défaut : Pending Review)\nBadges déterministes d'alerte"]

  PreApp -- "Délai SLA écoulé sans blocage" --> Approved["approved (Approuvé final)\nTransmis à Bi-Weekly Payroll & QuickBooks"]
  PreApp -- "Approbation anticipée" --> Approved
  PreApp -- "Rejeté par l'approbateur" --> Rejected["rejected"]

  Pending -- "Révision RH / Flotte isolée (RBAC)\n+ AI Pre-Check + Justification" --> Decision{"Décision ?"}
  Decision -- "Approuver" --> Approved
  Decision -- "Refuser" --> Rejected

  Policy["Policies & Limits + Copilote IA\n(Réglage SLA / Carte de confirmation de règle)"] -. "Journal immuable :\nexpense_policy_audit_logs" .-> Eval
```

</details>

---

## 🌐 Démonstration en Ligne (Live Demo)

Un environnement de démonstration public complet est directement accessible sans installation locale :

| Module Applicatif | URL Publique | Modalités d'Accès & Instructions de Connexion |
| :--- | :--- | :--- |
| **Console de Régulation Web (`web`)** | [schoolbus.pcytech.ca](https://schoolbus.pcytech.ca/)<br>*(Miroir : [schoolbusdispatchapp.web.app](https://schoolbusdispatchapp.web.app/))* | Sur l'écran de connexion, ouvrez **Demo Access** et cliquez sur **Demo Admin** pour entrer dans la console en tant qu'administrateur des opérations.<br>*(Remarque : accédez à `/?mode=ai` pour ouvrir directement le Copilote IA en mode PWA autonome)* |
| **Application Chauffeur & Accompagnateur (`driver_app`)** | [schoolbus.pcytech.ca/driver](https://schoolbus.pcytech.ca/driver)<br>*(Miroir : [schoolbusdispatchapp.web.app/driver](https://schoolbusdispatchapp.web.app/driver))* | Cliquez sur **« Quick Demo Credentials »** en bas du formulaire pour remplir les identifiants de test (`driver1d` / `Dispatch2026!`), sélectionnez le rôle **Driver** ou **Attendant**, puis appuyez sur **Sign In** pour tester les tournées, l'inspection Pre-trip et le pointage des élèves. |
| **Application Parent de Suivi en Direct (`parent_app`)** | [schoolbus.pcytech.ca/parent](https://schoolbus.pcytech.ca/parent)<br>*(Miroir : [schoolbusdispatchapp.web.app/parent](https://schoolbusdispatchapp.web.app/parent))* | Fonctionne par code d'accès temporaire sans mot de passe. Cliquez sur **« Demo Phone »** ou **« Demo Email »** pour renseigner le contact de test, appuyez sur **Continue**, puis touchez le bandeau ambré **« Dev Passcode (Tap to autofill) »** pour vous connecter instantanément et suivre la position GPS du bus sur la carte avec l'estimation d'arrivée (ETA). |
| **Point de terminaison MCP (Model Context Protocol)** | `https://dispatch-api-kv7qum3dca-nn.a.run.app/api/mcp` | Point de terminaison standard du protocole Anthropic MCP, permettant aux agents IA externes (Claude Desktop, Cursor, Gemini CLI) de se connecter en toute sécurité avec un jeton MCP. |

---

## 📱 Suite d'Applications & Liste des Fonctionnalités Principales

La plateforme est structurée autour d'un écosystème d'applications dédiées, répondant aux besoins spécifiques des régulateurs, des chauffeurs sur le terrain, des parents d'élèves et des services administratifs :

### 1. Console de Régulation & Gestion d'Exploitation (`web`)
*Console d'exploitation sur ordinateur et tablette conçue avec React, TypeScript et Tailwind CSS pour les répartiteurs, chefs de dépôt, responsables sécurité et comptables.*

- **Centre d'Action Opérationnel Fleet Pulse & Disposition Personnalisable** :
  - **Synchronisation Temps Réel Multi-Utilisateurs** : Cartes d'action en direct via Firestore (`onSnapshot`) couvrant les manques de chauffeurs/véhicules, retards de pointage, circuits incomplets, demandes de congé et remplacements, incidents élèves, défectuosités, dangers, notes de frais et synthèse des expirations CDL (`Expiré`, `<= 7 j`, `8–15 j`, `16–30 j`).
  - **Personnalisation par Utilisateur (Synchronisée en Base de Données)** : Mode **Customize Cards** permettant à chaque utilisateur de masquer des cartes, réorganiser l'ordre par glisser-déposer ou flèches, restaurer les cartes masquées ou réinitialiser la vue ; les préférences sont enregistrées par utilisateur dans Firestore (`user_preferences`) sur tous ses appareils.
  - **Navigation Épinglée** : Raccourci **Fleet Pulse** épinglé en haut du menu latéral gauche quel que soit le domaine actif, avec bouton de retour direct depuis le Radar de conformité.
- **Tableau de Répartition Interactif des Services** : Visualisation en colonnes des services du matin (AM), du midi (MD) et du soir (PM) avec indicateurs en direct (Non assigné, Planifié, Pointé, En cours, Terminé).
- **Planification Dynamique des Remplacements (Cover Drivers)** : Assignation en un clic de chauffeurs ou d'accompagnateurs remplaçants en cas de congés validés ou d'absences imprévues, éliminant les pénuries de dernière minute.
- **Gestion Complète du Parc de Véhicules** : Fiches d'inventaire détaillées (marque, modèle, capacité en passagers, accès fauteuil roulant, numéro de châssis VIN, odomètre, type de carburant).
- **Contrôle Réglementaire Semestriel (6 mois) & Conformité SAAQ / CVOR** : Compte à rebours automatique avant l'échéance des inspections gouvernementales obligatoires. Les véhicules dont le contrôle est dépassé ou signalant une défectuosité critique sont automatiquement bloqués et retirés des listes d'assignation.
- **Registre de Conformité des Chauffeurs & Accompagnateurs** : Suivi des classes de permis de conduire professionnel (CDL), des dates de renouvellement médical et des antécédents, avec alertes visuelles automatiques d'expiration.
- **Gestion des Lignes, Circuits & Fiches Élèves** : Définition des itinéraires avec séquencement des points d'arrêt, géolocalisation, horaires théoriques et liste nominative des élèves avec besoins d'assistance particuliers.
- **Gestion Complète des Transports Nolisés & Voyages Scolaires (Charters)** :
  - **Coordination Multi-Véhicules en Flotte** : Prise en charge des grands voyages scolaires nécessitant plusieurs véhicules (ex. convoi de 10 autobus) découpés en sous-services indépendants (chauffeur + véhicule + accompagnateur). Chaque équipage pointe ses arrivées de manière isolée tandis que chaque chauffeur ne visualise que sa propre mission.
  - **Recherche & Assignation Rapide des Équipages** : Recherche instantanée dans les fiches chauffeurs et accompagnateurs avec filtrage selon la classe de permis et les disponibilités.
  - **Publication en 1 Clic des Postes Vacants (Charter Openings)** : Publication des vacations nolisées non pourvues dans l'espace des postes vacants sous une catégorie dédiée, permettant la candidature directe depuis l'application mobile.
  - **Planificateur d'Itinéraire Type à 4 Étapes** : Planification standardisée aller-retour (#1 Prise en charge à l'école 08:00 → #2 Dépose à destination 08:30 → #3 Prise en charge retour l'après-midi 15:00 → #4 Dépose finale à l'école 15:30), avec personnalisation interactive des arrêts et synchronisation en temps réel.
  - **Transparence Tarifaire & Synchronisation Paie (Payroll)** : Configuration de forfaits distincts pour chauffeurs et accompagnateurs avec heures assurables (AE). Le taux validé est révélé au chauffeur dès son pointage mobile et transmis directement au registre de paie.
- **Atelier de Rémunération, Paie aux Deux Semaines (Bi-Weekly Payroll) & Export QuickBooks** :
  - Configuration flexible des grilles tarifaires des conseils scolaires, des taux horaires et des forfaits par tournée avec mise en cache globale instantanée.
  - Calcul automatisé des gains quotidiens, des crédits de jours fériés légaux (Statutory Holidays) et des remboursements de frais approuvés avec traçabilité dans `payroll_logs`.
  - **Détails de Feuille de Temps Chauffeur & Relevé PDF** : Bouton **Details** par chauffeur affichant le salaire sur 2 semaines, les heures assurables (AE/EI), le comparatif Semaine 1 / Semaine 2 et le détail de chaque service quotidien (`AM`/`PM`/`MIDDAY`/`CHARTER`), avec export **PDF A4**, **CSV** et **Excel (`.xlsx`)**.
  - **Intégration QuickBooks & Paie Canadienne** : Export en un clic vers **QuickBooks Online (QBO)** (`TimeActivity` CSV et synthèse), **QuickBooks Desktop Canada** (fichier natif `.IIF` `TIMEACT`) et **Wagepoint / ADP / Ceridian Powerpay (Canada)** (CSV conforme ARC/RE).
- **Moteur de Politiques de Remboursement & Assistant IA** :
  - **Règles Dynamiques RH & Flotte** : Plafonds cumulatifs par employé (période de paie aux deux semaines partagée avec la Paie, mensuel, annuel ou par demande) avec isolation stricte des permissions RH / Flotte et journalisation immuable dans `expense_policy_audit_logs`.
  - **Pré-approbation Automatisée & Délai Configurable (SLA)** : Les demandes standards conformes (ex. lavage d'autobus, lave-glace) passent en statut `pre_approved` (isolées de la finance) puis sont finalisées en `approved` après un délai configurable en jours calendaires (5 jours par défaut dans **Policies & Limits**) sans intervention manuelle. La page des remboursements s'ouvre par défaut sur **Pending Review** et inclut **Pre-Approved** dans les cartes de synthèse et les filtres rapides. Les demandes exigeant une preuve de réussite (ex. Road Test, Class 4 Knowledge Test) restent en révision manuelle.
  - **Catégorie Unique par Demande & Pré-vérification IA** : Impose une seule catégorie par demande (avec plusieurs reçus autorisés), vérifications déterministes de conformité, mise à jour des règles en langage naturel via le Copilote IA avec carte de confirmation et pré-vérification IA des pièces justificatives.
- **Agent IA Approbateur de Congés & Suivi sur 3 Jours** :
  - **Fenêtre Globale Agent IA Approbateur** : Fenêtre flottante dédiée (ancrage gauche/droite, agrandissement/réduction, badge non lu et alertes proactives) réservée aux administrateurs et approbateurs `time_off`. Pilotée en temps réel par Firestore `onSnapshot` (sans scrutation périodique), elle diffuse les nouvelles demandes, les confirmations de remplacement (`Pre-Approved` avec SLA de 24h / 2h avant départ) et l'historique d'approbation/refus en ligne.
  - **Pipeline 4 Étapes & Couverture par Dépôt** : Onglets dédiés en bas de la page Congés (**3-Day Pipeline & Stage Tracker** et **Regions & Yards Coverage**) mettant en évidence les remplacements publiés sans candidat (`Broadcasted · No Applicants`) et la couverture des quarts AM/PM par dépôt.
- **Cache Global Instantané & Défilement Virtuel** : Mise en cache persistante au niveau supérieur (mémoire + IndexedDB/`localStorage`) et virtualisation des tableaux (`@tanstack/react-virtual`) pour une navigation sans latence.
- **Publication des Lignes Vacantes & Candidatures Chauffeurs (Bidding)** : Diffusion des tournées ouvertes ou renforts temporaires auprès des chauffeurs. Analyse des candidatures et attribution transparente des circuits.
- **Traitement des Défectuosités, Dangers & Incidents** : Déclaration, catégorisation, photos justificatives et suivi de la résolution pour les anomalies mécaniques (Defects), dangers routiers (Hazards) et rapports de discipline élèves (Student Incidents).
- **Importation & Synchronisation BusPlanner Staging** : Importation et prévisualisation des lignes, arrêts et élèves depuis BusPlanner, comparaison des modifications et promotion automatisée ou en un clic vers les lignes actives.
- **Atelier de Paie Quotidienne de Répartition (`dispatch_payroll`)** : Console de validation quotidienne des rémunérations reliant les pointages chauffeurs à l'audit financier. Navigation par date, cartes KPI globales (Paie totale, Heures assujetties AE, En attente de révision, Synchronisé avec la comptabilité), filtrage par statut (`Approved`, `Pending Approval`, `Pending Checkout`, `Rejected`), filtres croisés par rôle et option de paie, approbation/rejet en ligne avec commentaires justifiés et navigation directe en 1 clic vers le Journal du service de paie.
- **Suite de Tests d'Automatisation QA E2E (`.agents/agents/qa-tester.md`)** : Agent d'assurance qualité autonome basé sur Chrome DevTools couvrant les modules Gestion des nolisés (Charter Trips), Réseau de circuits (Route Network), Circuits staging (Staging Routes) et Paie quotidienne de répartition (Dispatch Payroll) avec validation CRUD complète, surveillance zéro erreur console et audit des requêtes API.
- **Télémétrie & Synchronisation Externe** : Panneau de synchronisation centralisé avec BambooHR (données collaborateurs), Zonar (tracé GPS, arrêts au ralenti) et BusPlanner.
- **Matrice de Permissions Granulaire (RBAC)** : Contrôle d'accès strict par rôle protégeant les circuits, données RH, grilles salariales et paramètres système.
- **Gestion Sécurisée des Jetons MCP** : Génération et révocation de jetons Model Context Protocol sécurisés (hachage SHA-256) pour la connexion d'agents IA externes.

---

### 2. Application Mobile Chauffeur & Accompagnateur (`driver_app`)
*Application mobile multiplateforme et PWA conçue avec Flutter pour les chauffeurs d'autobus et les accompagnateurs scolaires.*

- **Planning Quotidien des Services** : Synthèse chronologique des tournées du matin, du midi et du soir avec numéros de circuit, bus attribué et heure de prise de service.
- **Feuille de Temps aux Deux Semaines (Bi-Weekly Timesheet)** : Onglet **Timesheet** synchronisé avec la paie aux deux semaines, affichant le total des salaires et heures assurables (AE/EI) sur 14 jours, le comparatif Semaine 1 / Semaine 2 et le détail quotidien de chaque service (circuit, type `AM`/`PM`, montant et heures par tournée).
- **Pointage Rapide Prise & Fin de Service (Check-In / Check-Out)** : Enregistrement instantané synchronisant le statut en temps réel avec le tableau de régulation central.
- **Module des Transports Nolisés Assignés (Assigned Charters)** : Fiches dédiées pour les voyages scolaires et nolisés affichant les détails de course, rôle à bord (chauffeur/accompagnateur), consignes particulières et aperçu compact de l'itinéraire en 4 étapes (#1 Prise, #2 Dépose, #3 Retour prise, #4 Retour dépose) avec horaires prévus. Comprend le pointage de prise/fin de mission, l'affichage immédiat du tarif validé (ex. `150,00 $ • 5,0h AE`), l'horodatage d'arrivée et de départ à chaque étape et la transmission directe en paie.
- **Feuille de Route & Navigation Arrêt par Arrêt** : Ordre séquentiel des arrêts, horaires prévus, nombre d'élèves à embarquer et assistance cartographique.
- **Pointage des Élèves à la Montée & Descente** : Validation rapide du statut de chaque élève par sélection tactile ou lecture de code-barres / QR code via la caméra, avec mise en évidence des absences signalées et des alertes médicales.
- **Ronde de Sécurité Réglementaire Schedule 5 (Pre-Trip Inspection)** : Liste de contrôle numérique obligatoire avant le départ conforme aux exigences réglementaires (MTO / SAAQ / CVOR). Enregistrement de l'odomètre, vérification des freins, issues de secours, feux et signalement des défectuosités bloquant le départ en cas de danger majeur.
- **Déclaration Immédiate de Défectuosités & Dangers** : Signalement sur le terrain des problèmes mécaniques ou imprévus de circulation avec prise de photos et notification instantanée du dispatch.
- **Candidature aux Lignes Vacantes (Route Bidding)** : Consultation des circuits vacants et des vacations supplémentaires proposées par la régulation avec soumission directe de candidature depuis le mobile.
- **Messagerie d'Équipe & Concierge IA Bureau (`Company Office Concierge`)** : Canal bidirectionnel avec la régulation et assistant conversationnel bilingue (EN/FR) vérifiant les tournées AM/PM assignées, les conflits et la conformité CDL des remplaçants, générant un aperçu de demande de congé, envoyant des cartes d'acceptation aux collègues désignés, diffusant automatiquement les quarts AM/PM ouverts (<= 2 jours) et notifiant les pré-approbations et validations finales en direct.
- **Notifications Push Automatisées (FCM)** : Rappels programmés avant la prise de poste, relances d'inspection pré-départ et notifications de modification de tournée.
- **Remboursements de Frais Dynamiques** : Soumission à catégorie unique par demande (plusieurs reçus autorisés), synchronisée en temps réel avec les plafonds de la console et le suivi du statut `Pre-Approved (5-Day Review)`.

---

### 3. Application Parent de Suivi en Direct (`parent_app`)
*Application mobile Flutter axée sur l'expérience parentale avec le thème Direction C (Family Bento), sombre et apaisant.*

- **Connexion Sécurisée Sans Mot de Passe (OTP)** : Authentification simple par numéro de téléphone SMS ou adresse courriel avec code d'accès temporaire à 6 chiffres et remplissage automatique des identifiants de démonstration.
- **Thème Direction C Gentler Streak Family Bento** : Palette sombre obsidienne (`#0B101D`) et ambre scolaire (`#FACC15`) avec des cartes d'information compactes laissant plus de 74 % de l'écran visible pour la carte en temps réel.
- **Navigation Claire à 3 Onglets** :
  - **🏠 Bento** : Carte interactive plein écran avec télémétrie GPS en direct, tracé de route avec accrochage, compte à rebours d'arrivée (`< 2 MINS AWAY`), barre de progression micro-étapes, appel direct du chauffeur et déclaration d'absence rapide.
  - **📅 Schedule (Horaires)** : Calendrier maître hebdomadaire comparé aux horaires de départ réels (ex. départ standard à 15h00 du lundi au jeudi vs 13h00 le vendredi), itinéraire arrêt par arrêt et alertes d'ajustement.
  - **📞 Support (Bureau de Régulation)** : Espace d'assistance avec messagerie en direct bidirectionnelle, guide des commandes SMS 24/7, appel d'urgence en un clic et sélecteur multi-enfants.
- **Affichage Épuré Sans Code Interne** : Les numéros de ligne techniques (`OCDSB-001`) sont masqués pour afficher uniquement le numéro de bus (`Bus #42`), le nom du chauffeur et les heures de passage.
- **Déclaration d'Absence Directe par le Parent** : Signalement en 1 clic de l'absence de l'enfant pour le matin ou le soir, alertant directement la régulation et retirant l'arrêt de la tournée du chauffeur.
- **Prise en Charge Multi-Enfants** : Basculement fluide entre les profils de plusieurs enfants pour suivre leurs circuits respectifs du matin et de l'après-midi.
- **Indicateurs d'État du Trajet en Direct** : Suivi des étapes clés du trajet (`SCHEDULED` Prévu, `EN_ROUTE` En route, `APPROACHING` Approche imminente, `BOARDED` À bord, `DROPPED_OFF` Déposé en toute sécurité, `ABSENT` Absent).
- **Alertes Personnalisables** : Notifications configurables à l'approche du bus (ex. 5 minutes avant), confirmation de montée à bord et confirmation de descente (par push, SMS ou courriel).

---

### 4. Copilote IA Opérationnel & Serveur Standard MCP
*Assistant vocal intelligent d'exploitation et interface standard pour agents d'intelligence artificielle.*

- **Interface Vocale Talkie-Walkie Mains Libres** : Dictée vocale continue (STT) et synthèse vocale haute définition (TTS) pour piloter les opérations sans clavier.
- **Architecture à Double Moteur** :
  - *Moteur Sémantique Intégré à Coût Zéro* : Zéro consommation de jetons API ; requêtes instantanées sur les circuits vacants, fiches véhicules et synthèses de paie.
  - *Moteur Génératif Gemini* : Prise en charge automatique pour les requêtes complexes, analyses d'impact et raisonnements opérationnels.
- **Cartes d'Actions Interactives (ActionCards)** : Affichage direct dans le fil de discussion de fiches interactives pour réassigner un chauffeur en un clic ou vérifier les signalements de sécurité.
- **Protocole Standard Anthropic MCP (`/api/mcp`)** : Point d'accès normalisé permettant aux outils IA (Claude Desktop, Cursor, Gemini CLI, agents autonomes) d'interroger les tournées et d'exécuter des actions avec des jetons sécurisés.

---

### 5. Microservice Backend Go Haute Performance (`server`)
*Microservice d'entreprise en langage Go déployé sur Google Cloud Run offrant une haute disponibilité et une montée en charge sans serveur.*

- **Architecture Propre & Modèle CQRS** : API REST ultra-rapide sous Go 1.24+ avec routeur Chi, optimisée pour le streaming temps réel et la télémétrie mobile.
- **Flux d'Absence par Courriel Sans Connexion** : Passerelle webhooks Twilio SendGrid / Amazon SES permettant aux chauffeurs de demander un congé par simple courriel et aux responsables de valider en 1 clic depuis leur boîte professionnelle via un lien signé sécurisé.
- **Passerelle SMS Twilio** : Expédition automatisée des codes de vérification OTP et des alertes critiques aux parents.
- **Moteur d'Intégration Externe** : Synchronisation continue avec BambooHR (fiches collaborateurs), Zonar Systems (points GPS et détection d'arrêts prolongés) et BusPlanner (horaires et circuits).
- **Archivage Réglementaire BigQuery** : Pipeline automatisé transférant les historiques de services, feuilles de présence et données de paie vers Google BigQuery pour un stockage pérenne, conforme et économique.

---

## 🌟 Avantages Clés & Fonctionnalités Majeures

### 1. Coûts d'Exploitation Minimes (Architecture Cloud Sans Serveur)
- Conçu intégralement sur **Firebase + Google Cloud Run** avec un modèle de tarification à l'usage réel.
- Réduction automatique des instances à zéro en dehors des heures de pointe d'exploitation, maintenant les coûts d'infrastructure à un niveau extrêmement bas pour les transporteurs indépendants.

### 2. Couverture Intégrale du Cycle d'Exploitation
- **Poste de Dispatch Quotidien** : Gestion des services du matin, du midi et du soir, avec suivi en temps réel de la présence des chauffeurs et de l'état des tournées.
- **Gestion des Lignes & des Élèves** : Géolocalisation des points d'arrêt, listes d'élèves par bus, correspondances domicile-établissement scolaire.
- **Conformité des Chauffeurs & Véhicules** : Alertes d'expiration des permis de conduire commerciaux (CDL), fiches techniques et disponibilité du parc de véhicules.
- **Grilles Tarifaires & Paie Quotidienne** : Taux horaires et forfaits par tournée personnalisés, calcul automatique et instantané des heures après validation du service.
- **Sécurité & Incidents en Exploitation** : Déclaration, traitement et suivi des défectuosités mécaniques (Defects), des dangers sur la route (Hazards) et des rapports d'incidents élèves.

### 3. Synchronisation Temps Réel sur Tous les Écrans
- Intégration réactive profonde via les écouteurs Firebase Firestore et WebSockets.
- Des arrivées aux arrêts jusqu'aux demandes de congé, fiches d'incidents et tableau de répartition : **toutes les pages se mettent à jour instantanément sans aucun rechargement manuel**.

### 4. Flux de Travail par Courriel Sans Connexion (Frictionless Email)
- **Demande de congé sans mot de passe** : Les chauffeurs et accompagnateurs peuvent déposer une demande d'absence en envoyant simplement un courriel depuis leur adresse vérifiée, sans avoir à se connecter à l'application.
- **Validation RH en 1 clic dans la boîte de messagerie** : Les responsables RH et superviseurs peuvent approuver ou refuser les demandes de congé directement depuis le courriel reçu dans leur boîte professionnelle via un lien sécurisé, sans ouvrir la console web.

### 5. Notifications Push Mobiles Automatisées (Firebase Cloud Messaging)
- Envoi automatique de notifications de rappel aux chauffeurs : pointage de prise de service (Check-in), inspection avant départ obligatoire (Pre-trip Inspection) et modifications de planning en direct.

### 6. Remplacement & Planification Anticipée des Chauffeurs
- Dès qu'une demande de congé est validée à l'avance, les régulateurs peuvent programmer immédiatement les chauffeurs remplaçants (Cover/Substitute) sur le calendrier de dispatch, évitant ainsi les pénuries d'effectifs de dernière minute.

### 7. Gestion Complète du Parc & Entretien Réglementaire
- **Contrôle de Sécurité Semestriel Obligatoire (6 mois)** : Suivi rigoureux des dates d'échéance des inspections gouvernementales semestrielles et annuelles avec alertes préventives.
- **Cycle d'Entretien Courant** : Suivi des vidanges d'huile, de l'usure des freins et des pneus. Les véhicules en cours de réparation sont automatiquement retirés de la liste des bus disponibles pour le dispatch.

### 8. Messagerie Instantanée d'Équipe Intégrée (Real-time Chat)
- Canal de communication opérationnel sécurisé en temps réel entre le centre de dispatch, les responsables de dépôt et les chauffeurs sur la route.

### 9. Assistant IA Opérationnel à Double Moteur & Entrée/Sortie Vocale (Dual-Engine AI Copilot & Voice I/O)
- **Architecture Intelligente à Double Moteur** :
  - **Moteur Sémantique Intégré à Coût Zéro (Zero-Cost Built-in Engine)** : Exécution instantanée sans consommation de jetons LLM pour les requêtes quotidiennes à haute fréquence (synthèse des tournées, quarts vacants, inventaire des véhicules, incidents élèves, annuaire RH, congés, paie et notes de frais).
  - **Moteur Génératif Gemini de Secours** : Escalade fluide vers l'API Gemini pour les requêtes complexes et le raisonnement avancé, avec gestion des quotas par utilisateur et prévention de dépassement.
- **Cartes d'Actions Interactives (ActionCards)** : Affichage dynamique de cartes structurées et cliquables au cœur de la discussion (synthèse des affectations, confirmation d'attribution, fiches véhicules, rapports d'incidents, grilles tarifaires et remboursements).
- **Entrée/Sortie Vocale Multilingue (Voice I/O)** :
  - Dictée vocale en direct via l'API Web Speech (Français, Anglais, Chinois).
  - Synthèse vocale de haute qualité (TTS) avec lecture automatique des réponses pour un usage mains-libres en mobilité.
- **Mode PWA Autonome Mobile** :
  - Installation directe en tant qu'application autonome sur mobile ou ordinateur.
  - Accédez à `/?mode=ai` pour bénéficier d'un assistant vocal plein écran style talkie-walkie.
- **Raccourcis Siri (iOS) & Assistant Vocal Android** :
  - Points d'accès dédiés `/api/assistant/shifts/today` (voie rapide sans coût IA) et `/api/assistant/chat`, authentifiés via les jetons personnels générés dans **Paramètres → Assistant Vocal**.
  - Isolation stricte selon le rôle (RBAC) : les régulateurs et le personnel de bureau obtiennent le décompte complet de la flotte, tandis que les chauffeurs et accompagnateurs n'entendent que leurs propres quarts assignés.

### 10. Intégration du Protocole Standard Anthropic Model Context Protocol (MCP)
- **Support Natif du Standard MCP** : Serveur MCP normalisé intégré prenant en charge le transport Stdio local (`server/cmd/mcp`) ainsi que le point de terminaison HTTP (`/api/mcp`).
- **Connectivité pour Agents IA Externes** : Permet aux outils IA externes (Claude Desktop, Cursor, Gemini CLI ou agents autonomes) d'interagir directement et en toute sécurité avec le dispatch pour consulter les plannings, identifier les lignes vacantes et effectuer des assignations.
- **Gestion Sécurisée des Jetons MCP** : Génération de jetons d'accès dédiés avec expiration personnalisée dans l'onglet **Paramètres (Settings)**, sécurisés par hachage SHA-256 et alignés sur les droits RBAC de l'opérateur.

### 11. Architecture RBAC Épurée & Sécurité Granulaire par Ligne (Row-Level Security)
- **Architecture de Déclarations Ultra-Légères (`Role + Overrides`)** : Gère 34 modules opérationnels à travers 12 rôles. Pour respecter strictement la limite de 1 000 octets des Custom Claims de Firebase Auth, les jetons ne stockent que le rôle de base et les deltas de substitution (`ovr`), conservant une taille ultra-compacte (< 50 octets) sans requêtes de base de données redondantes.
- **Règles de Sécurité en Production (`firestore.rules`)** : Vérifications de propriété des documents exécutées en mémoire sans coût de lecture additionnel :
  - **Isolation des Formulaires Opérationnels** : Les chauffeurs et accompagnateurs ne peuvent interroger et soumettre que leurs propres demandes de congé, signalements d'anomalies, incidents élèves, signalements de dangers routiers, remises de clés et demandes de remboursement.
  - **Visibilité Limitée aux Affectations** : Le personnel de terrain n'a accès qu'aux tournées, manifestes d'élèves et services qui lui sont formellement attribués (`myEmployeeId in assignedEmployeeIds`).
  - **Protection des Données Financières et Secrets d'Intégration** : L'approbation des heures est réservée aux régulateurs et consultable par la comptabilité ; les identifiants et collections de transition bloquent tout accès direct côté navigateur.

### 12. Archivage Sécurisé & Sauvegarde BigQuery
- Les données opérationnelles courantes restent dans Firestore pour une latence minimale et une synchronisation en direct.
- Les tournées terminées, journaux d'audit et relevés de présence sont archivés dans Google BigQuery, alliant conformité légale à long terme et sécurité des données sans surcharger les coûts de base de données.

### 13. Lignes staging BusPlanner
- **Staging Routes** affiche les services, arrêts et élèves importés depuis BusPlanner. Cette page n'affecte ni chauffeur, ni véhicule, ni accompagnateur.
- Un régulateur autorisé en écriture peut copier une ligne staging vers la ligne en service. Les affectations déjà en place restent inchangées.
- La copie automatique ne démarre qu'une fois la synchronisation BusPlanner activée. Chaque service est appliqué à 9 h, heure de Toronto, le jour ouvrable précédant sa date d'effet. Si ce jour tombe un week-end, la copie est avancée au vendredi à 9 h. L'ancien service continue pendant le week-end et se termine la veille calendaire de la date d'effet.
- Lorsque la synchronisation est désactivée, le mode démo recrée cinq lignes staging d'exemple chaque lundi à 9 h. Ces exemples ne sont pas copiés automatiquement vers les lignes en service. L'adresse BusPlanner par défaut est `https://school.mybusplanner.ca`.

### 14. Synchronisation externe et trace véhicule Zonar
- **External Data Sync** regroupe les réglages BambooHR, Zonar et BusPlanner. Les mots de passe et clés d'API restent sur le serveur et ne sont jamais renvoyés au navigateur.
- La synchronisation BambooHR lit uniquement les employés. Le relevé GPS Zonar et le renvoi des lignes vers Zonar sont deux interrupteurs distincts. Les données de ligne sont préparées localement et ne sont envoyées à Zonar qu'après activation du renvoi.
- Sur un arrêt de dispatch, la carte peut tracer le parcours Zonar du véhicule et ses arrêts au ralenti pour la journée du service, lorsque la synchronisation Zonar est activée.

---

## Architecture & Technologies

| Module | Technologies | Description |
| :--- | :--- | :--- |
| **Application Chauffeur (`driver_app`)** | **Flutter (Android / iOS / Web)** | Consultation des plannings de tournée, pointage, inspection Pre-trip, embarquement/débarquement des élèves avec scan, alertes de dispatch en temps réel |
| **Application Parent (`parent_app`)** | **Flutter (Android / iOS / Web)** | Connexion rapide sans mot de passe (code temporaire), suivi en direct de l'autobus sur carte OpenStreetMap, estimation d'arrivée (ETA), signalement d'absences |
| **Console Web de Dispatch (`web`)** | **React + TypeScript + Vite + Tailwind CSS** | Tableau de bord haute densité, planification des tournées, staging BusPlanner, affectations temporaires, conformité des véhicules et du personnel, Copilote IA vocal (PWA supporté) |
| **Serveur d'API Backend (`server`)** | **Go (Golang 1.24+) + Chi Router** | Microservices haute performance (architecture CQRS, passerelle SMS Twilio, staging BusPlanner, GPS Zonar, calcul d'itinéraires et ETA, Copilote IA à double moteur) |
| **Serveur MCP Standard (`server/cmd/mcp`)** | **Go + Anthropic MCP SDK** | Serveur officiel Model Context Protocol permettant aux outils Claude Desktop / Cursor d'exécuter des requêtes et actions de dispatch |
| **Données & Événements Cloud** | **Firebase / Firestore / Cloud Storage / Cloud Run** | Notifications push en temps réel, synchronisation d'événements distribués, hébergement sans serveur avec mise à l'échelle automatique |
| **Entrepôt de Données & Archivage** | **Google BigQuery** | Sauvegarde à long terme et analyses historiques conformes |

---

## Structure du Répertoire Monorepo

```text
DispatchFirebase/
├── driver_app/                          # Application Flutter chauffeurs & accompagnateurs
│   ├── lib/
│   │   ├── core/                        # Réseau, intercepteurs d'authentification & stockage
│   │   ├── features/                    # Tournées, paie, nolisés, messagerie, inspection, sécurité
│   │   └── firebase_options.dart.example# Modèle de configuration Firebase client
│   ├── test/                            # Suites complètes de tests unitaires P0-P2 (49+ tests)
│   ├── TESTING.md                       # Instructions de tests unitaires (EN / FR / ZH)
│   └── web/firebase-messaging-sw.js.example # Modèle de ServiceWorker Web Push
├── parent_app/                          # Application Flutter parents (suivi en direct & alertes)
│   ├── lib/                             # Couches cartographiques, BLoC, cartes Bento & volets
│   ├── test/                            # Suites de tests unitaires et de widgets P0-P2 (51 tests)
│   └── TESTING.md                       # Guide des tests de l'app parents (EN / FR / ZH)
├── web/                                 # Console de dispatch React + Vite
│   ├── .env.example                     # Modèle de variables d'environnement web
│   └── src/                             # Tableaux de bord, vues, composants, Copilote IA & gestion d'état
├── server/                              # Microservices backend en Go
│   ├── cmd/server/main.go               # Point d'entrée de l'API Web
│   ├── cmd/mcp/main.go                  # Point d'entrée du serveur MCP Anthropic
│   ├── cmd/seed/main.go                 # Outil de génération des données initiales
│   └── internal/                        # Auth, couche de données, ETA, courriel/SMS, moteur IA & handlers MCP
├── docs/                                # Spécifications, guides de tests (testing-guide.md) & manuels
├── deploy/                              # Scripts de déploiement Google Cloud Run & configurations Docker
├── pcyweb/                              # Portail public des transporteurs partenaires
├── design-demos/                        # Maquettes interactives et prototypes UI/UX
├── .env.example                         # Modèle de variables d'environnement globales
├── firestore.rules                      # Règles de sécurité Firestore
├── README.md                            # Documentation principale en anglais
├── README.fr.md                         # Documentation en français
└── README.zh-CN.md                      # Documentation en chinois simplifié
```

---

## Guide d'Installation & Configuration Locale

Tous les identifiants et clés de production ont été dissociés du code public. Suivez les étapes ci-dessous pour configurer votre environnement :

### 1. Configuration du Serveur Backend (`server`)

1. Copiez le modèle de configuration d'environnement :
   ```bash
   cp .env.example .env
   ```
2. Ouvrez le fichier `.env` et ajustez les réglages souhaités (les valeurs par défaut conviennent aux tests locaux).
3. Démarrez le serveur d'API Go :
   ```bash
   cd server
   go run ./cmd/server
   ```
   L'API backend sera accessible sur `http://localhost:8080`.
4. *(Facultatif)* Lancez le serveur MCP autonome en local :
   ```bash
   cd server
   go run ./cmd/mcp
   ```

---

### 2. Configuration de l'Application Chauffeur (`driver_app`)

1. Configurez Firebase :
   - **Méthode A (Recommandée)** : Exécutez `flutterfire configure` dans le répertoire `driver_app` pour lier votre projet Firebase.
   - **Méthode B** : Copiez les fichiers modèles et renseignez vos clés de projet :
     ```bash
     cd driver_app
     cp lib/firebase_options.dart.example lib/firebase_options.dart
     cp web/firebase-messaging-sw.js.example web/firebase-messaging-sw.js
     ```
2. Installez les dépendances et lancez l'application :
   ```bash
   flutter pub get
   flutter run -d chrome  # ou sur un émulateur Android / iOS
   ```

---

### 3. Configuration de l'Application Parent (`parent_app`)

L'application Parent se connecte directement à l'API Go sans nécessiter le SDK Firebase côté client :

```bash
cd parent_app
flutter pub get

# Lancement en mode développement local (par défaut sur http://localhost:8080)
flutter run -d chrome

# Compilation pour la production avec URL personnalisée de l'API backend
flutter build web --dart-define=API_BASE_URL=https://votre-domaine-api.com
```

---

### 4. Console Web de Régulation (`web`)

1. Configurez les variables d'environnement client :
   ```bash
   cd web
   cp .env.example .env.local
   ```
2. Installez les dépendances et démarrez le serveur Vite :
   ```bash
   npm install
   npm run dev
   ```
   Ouvrez votre navigateur à l'adresse `http://localhost:3000`.

---

## Sécurité & Bonnes Pratiques Open-Source

- **Gestion des Identifiants** : Ne committez **jamais** de fichiers contenant de vraies clés secrètes (`serviceAccountKey.json`, `firebase_options.dart`, `.env`). Ces fichiers sont strictement ignorés par le `.gitignore`.
- **Authentification d'API Stricte Sans Porte Dérobée** : Le microservice backend Go supprime définitivement les jetons mock non signés (`mock-token-*`, `mock-admin-token-*`). Toutes les routes protégées exigent des jetons MCP signés par HMAC-SHA256 (`dsp_mcp_...`) ou des jetons Firebase ID valides. Les comptes désactivés (`is_active = false`) sont immédiatement bloqués avec une erreur `403 Forbidden`. L'élévation de privilèges via en-têtes personnalisés (`X-User-Role`) est totalement proscrite.
- **Isolation de Session Client & Repli Hors-Ligne Sécurisé** : L'application chauffeur Flutter intègre `AuthenticatedHttpClient` pour injecter automatiquement les jetons Bearer valides et éliminer les faux jetons résiduels. Le repli de démonstration hors ligne n'est autorisé qu'en cas de panne réseau réelle (`transportFailed == true`) ; les rejets explicites du serveur (HTTP 401/403) bloquent immédiatement la connexion. Les jetons réels existants (Firebase JWT ou HMAC MCP) sont scrupuleusement préservés. L'identifiant de démonstration par défaut est aligné sur `EMP-2001` (David Miller) afin de garantir la correspondance d'identité requise par l'enregistrement des notifications push (`/api/public/devices/register`).
- **Garde d'API Publique & Limitation de Débit** : Les détails des shifts, les enregistrements d'appareils, les sorties de véhicules et les envois de rapports d'inspection nécessitent une session authentifiée. Les accès anonymes sont strictement limités aux catalogues en lecture seule (écoles, dépôts) et protégés contre l'usurpation d'adresses IP.
- **Règles de Sécurité Firestore en Production** : Le fichier `firestore.rules` applique l'héritage de rôles, les surcharges de modules et l'isolation au niveau de la ligne sans surcoût de facturation ; les clients mobiles et Web ciblent strictement leurs données avec des filtres précis (ex. `where('employeeId', '==', id)`).
- **Secrets d'Intégration** : Les identifiants BusPlanner, Zonar et BambooHR, ainsi que les collections staging, ne sont accessibles que par l'API backend.
- **Sécurité des Jetons MCP** : Les jetons MCP sont stockés sous forme de hachage SHA-256 dans Firestore. Le jeton brut n'est présenté qu'une seule fois à l'opérateur lors de sa génération.

---

## 🛠️ Guides d'Exploitation & de Cycle de Vie des Données

- 🧪 **[Guide Principal des Tests du Monorepo et Agent QA](docs/testing-guide.md#français)** ([English](docs/testing-guide.md#english) | [简体中文](docs/testing-guide.md#简体中文)) :
  - **Source Unique de Vérité** pour les tests de tout le projet : console Web (79 tests Vitest), application mobile chauffeur (49 tests Flutter), application de suivi parents (51 tests Flutter) et agent autonome de test QA sur navigateur ([`.agents/agents/qa-tester.md`](.agents/agents/qa-tester.md)).
  - Liens directs vers les guides spécialisés : [Tests unitaires Web](docs/unit-test-instructions.md), [Guide de tests Chauffeur](driver_app/TESTING.fr.md) et [Guide de tests Parents](parent_app/TESTING.fr.md).
- 📘 **[Guide d'Archivage Firestore TTL & Cloud Scheduler](docs/firestore-ttl-cloud-scheduler-instructions.md#français)** ([English](docs/firestore-ttl-cloud-scheduler-instructions.md#english) | [简体中文](docs/firestore-ttl-cloud-scheduler-instructions.md#简体中文)) :
  - Configuration du Time-to-Live (TTL) Firestore dans Google Cloud Console.
  - Mise en place de la tâche planifiée Cloud Scheduler unique (`/api/admin/archive/sync-all`) pour archiver les services, journaux d'audit et congés vers BigQuery au coût le plus bas.
  - Basculement transparent (Dual-Engine) entre le stockage chaud Firestore et l'archivage froid BigQuery.
- 🤖 **[Guide d'Installation du Modèle IA Local (Ollama + Qwen 3.5 2B)](docs/local-ai-ollama-setup-guide.md#français)** ([English](docs/local-ai-ollama-setup-guide.md#english) | [简体中文](docs/local-ai-ollama-setup-guide.md#简体中文)) :
  - Installation étape par étape sur VM Linux / Oracle Cloud ARM (`zstd`, Ollama, `qwen3.5:2b` avec `think: false`), tunnel SSH pour le développement local et vérification en un clic depuis **Paramètres système → Tester la connexion IA**.
- 🎙️ **[Guide de Configuration de l'Assistant Vocal (iOS Siri & Android)](docs/voice-assistant-setup-guide.fr.md)** ([English](docs/voice-assistant-setup-guide.md) | [简体中文](docs/voice-assistant-setup-guide.zh-CN.md)) :
  - Configurez Raccourcis Siri sur iOS et HTTP Shortcuts / MacroDroid sur Android pour consulter les quarts du jour en mains libres avec votre jeton personnel généré dans **Paramètres → Assistant Vocal**, avec isolation RBAC entre flotte et équipage.
- 📄 **[Manuel d'Exploitation du Parc (PDF)](docs/operations-manual-fr.pdf)** ([Word](docs/operations-manual-fr.docx) | [English PDF](docs/operations-manual-en.pdf) | [中文 PDF](docs/operations-manual-zh.pdf)) : Guide complet des opérations quotidiennes pour régulateurs, responsables de la sécurité et superviseurs de flotte.

---

## Licence

Ce projet est distribué sous la [Licence MIT](LICENSE).
