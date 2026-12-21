---
form: src/components/SubscriptionForm.vue
---

# Prenumeration och fakturering

Prenumerationsnyckeln låser upp funktionerna i Semaphore PRO och Enterprise på den här servern.
Dialogrutan aktiverar en nyckel och visar planen för den aktiva nyckeln: dess innehavare, status,
när den går ut och hur många Pro-användare, runners och andra resurser den tillåter och som
används. Den öppnas av en administratör från användarmenyn i Pro-utgåvan. Dialogrutan heter
**Upgrade to Semaphore PRO** tills en prenumeration är aktiv.

## Enter your PRO or EE key {#subscription-key}

Prenumerationsnyckeln som du fick med din PRO- eller Enterprise-prenumeration. Klistra in den här
eller läs in den från en fil med uppladdningsknappen och klicka sedan på **Activate New Key**.
Fältet krävs för aktivering.

Fältet är skrivskyddat när nyckeln anges i serverns konfiguration (`subscription.key` eller
`subscription.key_file`, eller variablerna `SEMAPHORE_SUBSCRIPTION_KEY` och
`SEMAPHORE_SUBSCRIPTION_KEY_FILE`): nyckeln kan då bara ändras där.

## Ladda upp nyckelfil {#subscription-upload}

Visas när ingen prenumeration har aktiverats ännu.

Läser in nyckeln från en fil på din dator (`.txt`, `.key`, `.pem` eller `.lic`) till fältet
ovanför. Nyckeln aktiveras inte förrän du klickar på **Activate New Key**.

## Nyckelåtgärder {#subscription-actionsMenu}

Visas när en prenumeration är aktiv eller har gått ut.

En meny med åtgärder för serverns nyckel:

- **Reload**: hämtar prenumerationens status på nytt, till exempel efter förnyelse.
- **Upload**: läser in en ny nyckel från en fil till fältet ovanför, på samma sätt som
  uppladdningsknappen.
- **Reset**: tar bort nyckeln från servern omedelbart, utan bekräftelse.

## Aktivera ny nyckel {#subscription-activate}

Aktiverar nyckeln i fältet på den här servern. Om nyckeln är giltig visas prenumerationens plan
nedanför. Om ditt konto ännu inte är en Pro-användare och planen har en ledig Pro-användarplats
frågar dialogrutan om ditt konto ska göras till Pro-användare.

En nyckel som redan är aktiverad rapporteras som en varning. Knappen är inaktiverad när nyckeln
anges i serverns konfiguration.

## Köp Pro {#subscription-buy}

Öppnar sidan i portalen för Semaphore där en PRO-prenumeration köps, i en ny webbläsarflik.

## Get 30-day free trial {#subscription-trial}

Visas medan ingen prenumeration är aktiv.

Öppnar sidan i portalen för Semaphore som utfärdar en nyckel för en kostnadsfri 30-dagars
provperiod, i en ny webbläsarflik. Klistra in nyckeln du får i fältet ovanför.
