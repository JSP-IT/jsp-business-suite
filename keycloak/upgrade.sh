#!/bin/bash
# Adds to an existing installation the Keycloak clients of the apps that joined Business Suite after its realm
# was first imported, with their roles and the roles of the default groups, and the settings that later releases need
# (such as the optional client scope offline_access of the dashboard), and the public client of the phone app Stock
# Counter. Clients that exist are left as they are, and running it again changes nothing.
#
#   docker compose exec keycloak bash /opt/keycloak/data/import/upgrade.sh
#
# Run it after adding the new settings to .env (suite-portal env-update) and `docker compose up -d`, which gives
# Keycloak the new client secrets. It signs in as Keycloak's own administrator (KEYCLOAK_ADMIN_USER); if you have
# changed that password in Keycloak, give the new one: docker compose exec -e KC_ADMIN_PASSWORD=... keycloak bash ...
set -euo pipefail

kc=/opt/keycloak/bin/kcadm.sh
realm=jsp-suite
tmp=$(mktemp -d)
export KC_CLI_CONFIG=$tmp/kcadm.config
trap 'rm -rf "$tmp"' EXIT

"$kc" config credentials --config "$KC_CLI_CONFIG" --server http://localhost:8080 --realm master \
  --user "$KC_BOOTSTRAP_ADMIN_USERNAME" --password "${KC_ADMIN_PASSWORD:-$KC_BOOTSTRAP_ADMIN_PASSWORD}" >/dev/null

client_id() {
  "$kc" get clients --config "$KC_CLI_CONFIG" -r "$realm" -q clientId="$1" -q exact=true --fields id --format csv --noquotes
}

# add_client <client id> <name> <public URL> <client secret> <roles> <role of Administrators> <of Managers> <of Staff>
#            [<group>:<role>...]
# "-" is no role. The last one gives a role to other groups.
add_client() {
  local cid=$1 name=$2 url=$3 secret=$4 roles=$5 id
  local groups="Administrators:$6 Managers:$7 Staff:$8 ${9:-}"
  if [ -z "$url" ] || [ -z "$secret" ]; then
    echo "$cid: its address or client secret is missing. Run suite-portal env-update and docker compose up -d first." >&2
    return 1
  fi
  id=$(client_id "$cid")
  if [ -n "$id" ]; then
    echo "$cid: the client exists; left as it is."
  else
    "$kc" create clients --config "$KC_CLI_CONFIG" -r "$realm" -f - >/dev/null <<JSON
{
  "clientId": "$cid",
  "name": "$name",
  "enabled": true,
  "protocol": "openid-connect",
  "publicClient": false,
  "clientAuthenticatorType": "client-secret",
  "secret": "$secret",
  "rootUrl": "$url",
  "baseUrl": "/",
  "redirectUris": ["$url/auth/oidc/callback"],
  "webOrigins": [],
  "standardFlowEnabled": true,
  "implicitFlowEnabled": false,
  "directAccessGrantsEnabled": false,
  "serviceAccountsEnabled": false,
  "frontchannelLogout": false,
  "fullScopeAllowed": true,
  "attributes": {
    "pkce.code.challenge.method": "S256",
    "post.logout.redirect.uris": "$url/"
  },
  "protocolMappers": [
    {
      "name": "client roles in tokens",
      "protocol": "openid-connect",
      "protocolMapper": "oidc-usermodel-client-role-mapper",
      "consentRequired": false,
      "config": {
        "usermodel.clientRoleMapping.clientId": "$cid",
        "claim.name": "resource_access.$cid.roles",
        "multivalued": "true",
        "jsonType.label": "String",
        "id.token.claim": "true",
        "access.token.claim": "false",
        "userinfo.token.claim": "true",
        "introspection.token.claim": "true"
      }
    }
  ],
  "defaultClientScopes": ["web-origins", "acr", "basic", "profile", "roles", "email"],
  "optionalClientScopes": []
}
JSON
    id=$(client_id "$cid")
    echo "$cid: client added."
  fi
  for role in $roles; do
    if ! "$kc" get "clients/$id/roles/$role" --config "$KC_CLI_CONFIG" -r "$realm" >/dev/null 2>&1; then
      "$kc" create "clients/$id/roles" --config "$KC_CLI_CONFIG" -r "$realm" -s name="$role" >/dev/null
    fi
  done
  # The default groups get the same roles as in a new installation. Groups that were renamed or removed are skipped.
  for pair in $groups; do
    if [ "${pair##*:}" = - ]; then continue; fi
    if "$kc" add-roles --config "$KC_CLI_CONFIG" -r "$realm" --gname "${pair%%:*}" --cclientid "$cid" --rolename "${pair##*:}" >/dev/null 2>&1; then
      echo "$cid: group ${pair%%:*} has the role ${pair##*:}."
    fi
  done
}

# add_group <name> <client id>:<role>...: a new group. One that exists is left as it is.
add_group() {
  local name=$1 pair
  shift
  if "$kc" get groups --config "$KC_CLI_CONFIG" -r "$realm" -q search="$name" -q exact=true --fields name --format csv --noquotes |
    grep -x "$name" >/dev/null; then
    echo "group $name: exists; left as it is."
    return
  fi
  "$kc" create groups --config "$KC_CLI_CONFIG" -r "$realm" -s name="$name" >/dev/null
  for pair in "$@"; do
    "$kc" add-roles --config "$KC_CLI_CONFIG" -r "$realm" --gname "$name" --cclientid "${pair%%:*}" --rolename "${pair##*:}" >/dev/null 2>&1 ||
      echo "group $name: ${pair%%:*} is not in the suite; left out."
  done
  echo "group $name: added."
}

# The suite bar: an app asks the dashboard for the bell's count with its own access token, and the dashboard asks every
# app with the same token. Keycloak leaves the client that got the token out of its audience, so without this mapper the
# app refuses the token and its own notifications are missing from the count.
own_audience() {
  local cid=$1 id
  id=$(client_id "$cid")
  if [ -z "$id" ] || "$kc" get "clients/$id/protocol-mappers/models" --config "$KC_CLI_CONFIG" -r "$realm" --fields name --format csv --noquotes |
    grep -x "own audience" >/dev/null; then
    return
  fi
  "$kc" create "clients/$id/protocol-mappers/models" --config "$KC_CLI_CONFIG" -r "$realm" -i -f - >/dev/null <<JSON
{
  "name": "own audience",
  "protocol": "openid-connect",
  "protocolMapper": "oidc-audience-mapper",
  "consentRequired": false,
  "config": {
    "included.client.audience": "$cid",
    "id.token.claim": "false",
    "access.token.claim": "true",
    "introspection.token.claim": "true"
  }
}
JSON
  echo "$cid: its access tokens now include itself, for the bell's count."
}

# app_audiences <client id> <client id of an app it calls>...: an app calls the others with the person's token. Keycloak puts
# only the apps where the person has a role into its audience, so an app without a role answered "sign in again". With
# these mappers it can tell that the person has no role there, and the calling app leaves it out.
app_audiences() {
  local cid=$1 id have app models=
  shift
  id=$(client_id "$cid")
  if [ -z "$id" ]; then return; fi
  have=$("$kc" get "clients/$id/protocol-mappers/models" --config "$KC_CLI_CONFIG" -r "$realm" --fields name --format csv --noquotes)
  for app in "$@"; do
    if grep -qx "$app audience" <<<"$have"; then continue; fi
    models="$models${models:+,}{\"name\":\"$app audience\",\"protocol\":\"openid-connect\",\"protocolMapper\":\"oidc-audience-mapper\",
      \"consentRequired\":false,\"config\":{\"included.client.audience\":\"$app\",\"id.token.claim\":\"false\",
      \"access.token.claim\":\"true\",\"introspection.token.claim\":\"true\"}}"
  done
  if [ -z "$models" ]; then return; fi
  "$kc" create "clients/$id/protocol-mappers/add-models" --config "$KC_CLI_CONFIG" -r "$realm" -f - >/dev/null <<<"[$models]"
  echo "$cid: the apps it calls can tell when a person has no role in them."
}

# The suite's name on the sign-in pages and of the dashboard's client: "Business Suite" since 0.19.0. A name you have
# changed is kept.
new_name="Business Suite"
id=$(client_id suite-portal)
for old_name in "JSP Business Suite" "JSP-IT Business Suite"; do
  if [ "$("$kc" get "realms/$realm" --config "$KC_CLI_CONFIG" --fields displayName --format csv --noquotes)" = "$old_name" ]; then
    "$kc" update "realms/$realm" --config "$KC_CLI_CONFIG" -s displayName="$new_name" -s displayNameHtml="$new_name"
    echo "The sign-in pages now say $new_name."
  fi
  if [ -n "$id" ] && [ "$("$kc" get "clients/$id" --config "$KC_CLI_CONFIG" -r "$realm" --fields name --format csv --noquotes)" = "$old_name" ]; then
    "$kc" update "clients/$id" --config "$KC_CLI_CONFIG" -r "$realm" -s name="$new_name"
  fi
done

# optional_scope <client scope> <what needs it>: gives the dashboard's client an optional client scope.
optional_scope() {
  local scope=$1 purpose=$2 scope_id= sid sname
  while IFS=, read -r sid sname; do
    if [ "$sname" = "$scope" ]; then scope_id=$sid; fi
  done < <("$kc" get client-scopes --config "$KC_CLI_CONFIG" -r "$realm" --fields id,name --format csv --noquotes)
  if [ -z "$scope_id" ]; then
    echo "suite-portal: the realm has no client scope $scope, so $purpose will not work." >&2
  elif "$kc" get "clients/$id/optional-client-scopes" --config "$KC_CLI_CONFIG" -r "$realm" --fields name --format csv --noquotes |
    grep -qx "$scope"; then
    echo "suite-portal: the optional client scope $scope is there; left as it is."
  else
    "$kc" update "clients/$id/optional-client-scopes/$scope_id" --config "$KC_CLI_CONFIG" -r "$realm" -n -b '{}' >/dev/null
    echo "suite-portal: the optional client scope $scope was added for $purpose."
  fi
}

# The dashboard's calendar subscription keeps an offline token for each subscriber, so the dashboard's client gets
# the optional client scope offline_access. People also need the realm role offline_access, which the realm's default
# roles give to everyone added in the console; the first administrator was imported without them.
# Since 0.5.0 the export and import read and create people through Keycloak's admin API, which accepts only tokens
# whose audience includes it: the optional client scope kc-admin-api adds it, for those tokens only.
if [ -n "$id" ]; then
  optional_scope offline_access "calendar subscriptions"
  optional_scope kc-admin-api "the export and import"
fi
if [ -n "${SUITE_ADMIN_EMAIL:-}" ] && [ -n "$("$kc" get users --config "$KC_CLI_CONFIG" -r "$realm" \
  -q username="$SUITE_ADMIN_EMAIL" -q exact=true --fields id --format csv --noquotes)" ]; then
  "$kc" add-roles --config "$KC_CLI_CONFIG" -r "$realm" --uusername "$SUITE_ADMIN_EMAIL" --rolename "default-roles-$realm" >/dev/null
  echo "$SUITE_ADMIN_EMAIL: has the realm's default roles (offline_access)."
  # Since 0.5.0 the dashboard's import gives people their app roles by client id, which needs the client list.
  "$kc" add-roles --config "$KC_CLI_CONFIG" -r "$realm" --uusername "$SUITE_ADMIN_EMAIL" --cclientid realm-management \
    --rolename view-clients >/dev/null
  echo "$SUITE_ADMIN_EMAIL: may read the client list (view-clients), for the dashboard's import."
fi

# Apps that joined in 0.3.0.
add_client business-calendar "Business Calendar" "${CALENDAR_URL:-}" "${CALENDAR_CLIENT_SECRET:-}" \
  "viewer editor admin" admin editor viewer
add_client price-list-builder "Price List Builder" "${PRICELISTS_URL:-}" "${PRICELISTS_CLIENT_SECRET:-}" \
  "viewer editor admin" admin editor viewer
# Apps that joined in 0.6.0.
add_client equipment-checkout "Equipment Checkout" "${EQUIPMENT_URL:-}" "${EQUIPMENT_CLIENT_SECRET:-}" \
  "user admin" admin user user
add_client handover-log "Handover Log" "${HANDOVERS_URL:-}" "${HANDOVERS_CLIENT_SECRET:-}" \
  "employee supervisor admin" admin supervisor employee
# Since 0.8.0 Cashflow Planner (in the suite since 0.6.0 as a browser app) runs in server mode with sign-in.
add_client cashflow-planner "Cashflow Planner" "${CASHFLOW_URL:-}" "${CASHFLOW_CLIENT_SECRET:-}" \
  "viewer editor admin" admin editor -
# Apps that joined in 0.16.0.
add_client staff-manager "Staff Manager" "${STAFF_URL:-}" "${STAFF_CLIENT_SECRET:-}" \
  "employee supervisor admin" admin supervisor employee
add_client timesheet "Timesheet" "${TIMESHEET_URL:-}" "${TIMESHEET_CLIENT_SECRET:-}" \
  "employee supervisor admin" admin supervisor employee
# Apps that joined in 0.20.0.
add_client customer-management "Customer Management" "${CUSTOMERS_URL:-}" "${CUSTOMERS_CLIENT_SECRET:-}" \
  "viewer editor admin" admin editor viewer Finance:editor
add_client project-management "Project Management" "${PROJECTS_URL:-}" "${PROJECTS_CLIENT_SECRET:-}" \
  "employee manager admin" admin manager employee
add_client invoicing "Invoicing" "${INVOICES_URL:-}" "${INVOICES_CLIENT_SECRET:-}" \
  "viewer editor admin" admin editor - Finance:editor

# Groups that joined in 0.18.0, for a person who takes care of the finances or the staff.
add_group Finance suite-portal:user contract-reminder:editor quotation-calculator:user price-list-builder:editor cashflow-planner:editor \
  customer-management:editor invoicing:editor
add_group HR suite-portal:user employee-onboarding:admin document-expiry-tracker:editor staff-manager:admin

# Since 0.16.0 the bell inside an app also counts the app's own notifications.
for cid in business-checklists meeting-minutes office-booking contract-reminder document-expiry-tracker employee-onboarding \
  quotation-calculator business-calendar price-list-builder equipment-checkout handover-log cashflow-planner \
  staff-manager timesheet customer-management project-management invoicing; do
  own_audience "$cid"
done

# Since 0.19.0 signing out anywhere in the suite signs the person out everywhere: Keycloak tells the dashboard and the
# apps at their internal addresses, as in compose.yaml. An address you have set yourself is kept.
sign_out_url() {
  local cid=$1 url=http://$2/auth/oidc/backchannel-logout id
  id=$(client_id "$cid")
  if [ -z "$id" ]; then return; fi
  if "$kc" get "clients/$id" --config "$KC_CLI_CONFIG" -r "$realm" --fields 'attributes(*)' |
    grep -q '"backchannel.logout.url" *: *"[^"]'; then return; fi
  "$kc" update "clients/$id" --config "$KC_CLI_CONFIG" -r "$realm" -s "attributes.\"backchannel.logout.url\"=$url" \
    -s 'attributes."backchannel.logout.session.required"="true"' \
    -s 'attributes."backchannel.logout.revoke.offline.tokens"="false"' >/dev/null
  echo "$cid: is told when a person signs out anywhere in the suite."
}
sign_out_url suite-portal portal:8080
sign_out_url business-checklists checklists:3000
sign_out_url meeting-minutes meetings:3000
sign_out_url office-booking booking:8080
sign_out_url contract-reminder contracts:8080
sign_out_url document-expiry-tracker documents:8080
sign_out_url employee-onboarding onboarding:8080
sign_out_url quotation-calculator quotes:8080
sign_out_url business-calendar calendar:8080
sign_out_url price-list-builder pricelists:8080
sign_out_url equipment-checkout equipment:8080
sign_out_url handover-log handovers:8080
sign_out_url cashflow-planner cashflow:8080
sign_out_url staff-manager staff:3000
sign_out_url timesheet timesheet:8080
sign_out_url customer-management customers:8080
sign_out_url project-management projects:3000
sign_out_url invoicing invoices:8080

# Since 0.18.0: the apps that each app calls, as in compose.yaml.
app_audiences document-expiry-tracker business-checklists employee-onboarding
app_audiences meeting-minutes business-checklists employee-onboarding office-booking contract-reminder document-expiry-tracker quotation-calculator price-list-builder equipment-checkout handover-log cashflow-planner staff-manager business-calendar
app_audiences contract-reminder quotation-calculator business-checklists employee-onboarding document-expiry-tracker
app_audiences employee-onboarding office-booking document-expiry-tracker
app_audiences quotation-calculator price-list-builder contract-reminder
app_audiences business-calendar business-checklists meeting-minutes office-booking contract-reminder document-expiry-tracker employee-onboarding quotation-calculator price-list-builder equipment-checkout handover-log cashflow-planner staff-manager
app_audiences handover-log equipment-checkout business-checklists employee-onboarding
app_audiences cashflow-planner quotation-calculator contract-reminder
app_audiences timesheet quotation-calculator
# Since 0.20.0: customers, projects and invoices.
app_audiences meeting-minutes customer-management project-management invoicing
app_audiences contract-reminder customer-management invoicing
app_audiences quotation-calculator customer-management project-management invoicing
app_audiences business-calendar project-management invoicing
app_audiences cashflow-planner invoicing
app_audiences timesheet customer-management project-management
app_audiences customer-management quotation-calculator contract-reminder project-management invoicing meeting-minutes
app_audiences project-management customer-management quotation-calculator contract-reminder staff-manager timesheet invoicing business-checklists employee-onboarding
app_audiences invoicing customer-management quotation-calculator contract-reminder price-list-builder timesheet project-management
# Since 0.21.0: what has been invoiced, and a project opened in Timesheet.
app_audiences timesheet invoicing
app_audiences quotation-calculator timesheet
# Since 0.22.0: the days that a person is away, in the week of Timesheet, and new employees for an onboarding plan.
app_audiences timesheet staff-manager
app_audiences employee-onboarding staff-manager

# Since 0.15.0 the phone app Stock Counter counts Equipment Checkout's items with the person's own token: a public
# client with PKCE, whose access tokens carry Equipment Checkout's audience and the person's roles there.
eq=$(client_id equipment-checkout)
if [ -z "$eq" ]; then
  echo "stock-counter: Equipment Checkout is not in the suite, so the client is not added."
else
  id=$(client_id stock-counter)
  if [ -n "$id" ]; then
    echo "stock-counter: the client exists; left as it is."
  else
    "$kc" create clients --config "$KC_CLI_CONFIG" -r "$realm" -f - >/dev/null <<'JSON'
{
  "clientId": "stock-counter",
  "name": "Stock Counter",
  "description": "Android app: counts Equipment Checkout's items by their QR labels",
  "enabled": true,
  "protocol": "openid-connect",
  "publicClient": true,
  "redirectUris": ["fi.jspit.stockcounter:/oauth2redirect"],
  "webOrigins": [],
  "standardFlowEnabled": true,
  "implicitFlowEnabled": false,
  "directAccessGrantsEnabled": false,
  "serviceAccountsEnabled": false,
  "consentRequired": false,
  "frontchannelLogout": false,
  "fullScopeAllowed": false,
  "attributes": {
    "pkce.code.challenge.method": "S256",
    "oauth2.device.authorization.grant.enabled": "false",
    "oidc.ciba.grant.enabled": "false"
  },
  "protocolMappers": [
    {
      "name": "equipment-checkout audience",
      "protocol": "openid-connect",
      "protocolMapper": "oidc-audience-mapper",
      "consentRequired": false,
      "config": {
        "included.client.audience": "equipment-checkout",
        "id.token.claim": "false",
        "access.token.claim": "true",
        "introspection.token.claim": "true"
      }
    }
  ],
  "defaultClientScopes": ["web-origins", "acr", "basic", "profile", "roles", "email"],
  "optionalClientScopes": []
}
JSON
    id=$(client_id stock-counter)
    echo "stock-counter: client added."
  fi
  for role in user admin; do
    rid=$("$kc" get "clients/$eq/roles/$role" --config "$KC_CLI_CONFIG" -r "$realm" --fields id --format csv --noquotes 2>/dev/null || true)
    if [ -n "$rid" ]; then
      "$kc" create "clients/$id/scope-mappings/clients/$eq" --config "$KC_CLI_CONFIG" -r "$realm" \
        -b "[{\"id\":\"$rid\",\"name\":\"$role\"}]" >/dev/null
      echo "stock-counter: its tokens may carry the Equipment Checkout role $role."
    fi
  done
fi
echo "Done. People who are signed in may need to sign in again to see the new apps."
