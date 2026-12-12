# Guide de configuration de l'assistant vocal (iOS Siri & Android)

**Langues :** [English](voice-assistant-setup-guide.md) | Français | [简体中文](voice-assistant-setup-guide.zh-CN.md)

Ce guide explique comment connecter **Raccourcis Siri (iOS)** et **Raccourcis / Widgets Android** à l'API Dispatch pour consulter les quarts de travail du jour en mains libres.

## Contrôle d'accès par rôle (RBAC)

Chaque requête est authentifiée via un jeton d'accès personnel (`Authorization: Bearer dsp_mcp_...`) et vérifiée en temps réel par rapport au statut et aux permissions de l'employé dans Firestore :

- **Rôles Flotte & Bureau** (`admin`, `dispatcher`, `manager`, `supervisor`, `office staff`, `fleet`, `studentcare`, `HR`, `payroll`, `training`, ou tout utilisateur disposant d'un accès en lecture à `dispatch`) :
  - Reçoit les totaux de toute la flotte pour la date cible (total des quarts, répartition AM / Midi / PM, quarts non assignés, chauffeurs pointés, alertes rouges).
  - Peut ajouter `?scope=mine` pour n'entendre que ses propres quarts assignés.
- **Rôles Équipage** (`driver`, `helper` / `attendant`) :
  - Strictement limité à **ses propres quarts assignés** pour la date cible (numéros de route, type de quart, heure du premier arrêt, numéro d'unité). Les quarts des autres chauffeurs ne sont jamais exposés.
- **Comptes désactivés ou non autorisés** :
  - Rejetés immédiatement avec `403 Forbidden`.

---

## Étape 1 : Générer votre jeton d'accès personnel

1. Connectez-vous à la console Web Dispatch et ouvrez **Paramètres** (**Settings**).
2. Faites défiler jusqu'à **Assistant Vocal (iOS Siri & Android Shortcuts)**.
3. Choisissez la durée de validité (`30 jours`, `90 jours` ou `365 jours`) puis cliquez sur **Générer mon jeton**.
4. Cliquez sur **Tester aujourd'hui** pour prévisualiser la réponse vocale exacte correspondant à votre rôle.
5. Cliquez sur **Copier Bearer** pour copier `Bearer dsp_mcp_...`.

---

## Étape 2A : Configuration iOS (Raccourcis Apple + Siri)

### Option 1 : Raccourci instantané « Quarts aujourd'hui » (Recommandé — Zéro coût IA)

Ouvrez l'application **Raccourcis** (Shortcuts) sur iPhone et touchez **`+`** :

1. **Obtenir le contenu de l'URL** (*Get Contents of URL*)
   - URL : `https://<votre-hote-api>/api/assistant/shifts/today?lang=fr`
   - Méthode : `GET`
   - En-têtes : Ajoutez `Authorization` = `Bearer <votre-jeton>` (n'oubliez pas l'espace après `Bearer`)
2. **Obtenir un dictionnaire à partir de l'entrée** (*Get Dictionary from Input*)
   - Entrée : `Contenu de l'URL`
3. **Obtenir la valeur du dictionnaire** (*Get Dictionary Value*)
   - Obtenir `Valeur` pour la clé : `reply` (tout en minuscules)
   - Dictionnaire : sortie de l'étape 2
4. **Énoncer le texte** (*Speak Text*)
   - Texte : `Valeur du dictionnaire`
5. **Afficher le résultat** (*Show Result*) *(recommandé)*
   - Résultat : `Valeur du dictionnaire`
6. Renommez le raccourci **Quarts aujourd'hui**.

Dites ensuite : **« Dis Siri, Quarts aujourd'hui »** sur iPhone, Apple Watch, AirPods, CarPlay ou HomePod.

### Option 2 : Raccourci vocal en langage naturel (Poser toute question)

Créez un raccourci avec ces 6 actions :

1. **Dicter le texte** (*Dictate Text*, réglez *Arrêter d'écouter* sur *Après une pause*).
2. **Obtenir le contenu de l'URL** (*Get Contents of URL*)
   - URL : `https://<votre-hote-api>/api/assistant/chat`
   - Méthode : `POST`
   - En-têtes : `Authorization` = `Bearer <votre-jeton>`
   - Corps de la requête : `JSON` -> Ajoutez un champ Texte `text` = `Texte dicté` (et optionnellement `lang` = `fr`)
3. **Obtenir un dictionnaire à partir de l'entrée** -> `Contenu de l'URL`
4. **Obtenir la valeur du dictionnaire** -> clé `reply`
5. **Énoncer le texte** -> `Valeur du dictionnaire`
6. **Afficher le résultat** -> `Valeur du dictionnaire`

Renommez-le **Assistant Dispatch**. Les questions sur le nombre de quarts (*« Combien de quarts aujourd'hui ? »*, *« Combien de quarts demain ? »*, *« Mes quarts aujourd'hui »*) empruntent la voie rapide déterministe ; les questions plus complexes des rôles autorisés sont transmises à AI Copilot.

---

## Étape 2B : Configuration Android (HTTP Shortcuts / MacroDroid)

### Option 1 : HTTP Shortcuts (Gratuit, Open-Source — Widget & Tuile rapide)

1. Installez **HTTP Shortcuts** depuis Google Play ou F-Droid.
2. Touchez **`+`** -> **Regular HTTP Shortcut**.
3. Configurez :
   - **Name** : `Quarts aujourd'hui`
   - **Method** : `GET`
   - **URL** : `https://<votre-hote-api>/api/assistant/shifts/today?lang=fr`
   - **Headers** : `Authorization` = `Bearer <votre-jeton>`
4. Dans **Response Handling** :
   - Type d'affichage : **Show Dialog** ou **Show Toast**
   - Ou dans **Scripting -> Run on Success**, extrayez `reply` :
     ```javascript
     const data = JSON.parse(response.body);
     showDialog(data.reply, "Quarts du jour");
     ```
5. Appuyez longuement sur le raccourci -> **Place on Home Screen** (ou ajoutez-le aux tuiles de paramètres rapides Android).

### Option 2 : MacroDroid / Tasker (Voix mains libres + Synthèse vocale)

1. Créez une macro déclenchée par un **Widget d'écran d'accueil**, un **bouton Bluetooth** ou une **routine Google Assistant**.
2. Ajoutez l'action **HTTP Request** :
   - `GET https://<votre-hote-api>/api/assistant/shifts/today?lang=fr` (ou `POST /api/assistant/chat` avec `{"text": "[voice_input]", "lang": "fr"}`)
   - En-tête : `Authorization: Bearer <votre-jeton>`
   - Enregistrez la réponse dans une variable texte et extrayez la clé JSON `reply`.
3. Ajoutez l'action **Speak Text** avec la valeur `reply` extraite.

---

## Référence API

| Endpoint | Méthode | Usage | Clés de réponse |
| --- | --- | --- | --- |
| `/api/assistant/shifts/today` | `GET` | Comptage et résumé rapide des quarts du jour (`America/Toronto`). Options `?lang=en\|fr`, `?scope=mine`. | `reply`, `summary` |
| `/api/assistant/shifts?date=YYYY-MM-DD` | `GET` | Résumé rapide des quarts pour une date donnée. | `reply`, `summary` |
| `/api/assistant/chat` | `POST` | Requête vocale en langage naturel (`{"text": "...", "lang": "fr"}`). Voie rapide pour les comptages ; délègue les requêtes complexes à AI Copilot. | `reply`, `source` |

---

## Dépannage

| Problème | Cause probable | Solution |
| --- | --- | --- |
| `401 Unauthorized` | Espace manquant après `Bearer` ou jeton expiré | Recopiez `Bearer <jeton>` depuis Paramètres Web -> Assistant Vocal |
| `403 Forbidden` | Compte désactivé ou rôle sans accès aux quarts | Vérifiez le statut actif et le rôle dans la console Web |
| Impossible de lire `reply` | Mauvaise méthode HTTP ou erreur d'URL | Vérifiez que l'URL se termine par `/api/assistant/shifts/today` (`GET`) ou `/api/assistant/chat` (`POST`) |
