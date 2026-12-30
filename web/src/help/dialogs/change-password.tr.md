---
form: src/components/ChangePasswordForm.vue
---

# Parolayı değiştir

Semaphore'a kullanıcı adı ve parolayla giriş yapmak için yeni bir parola belirler. Yeni parola,
**Kaydet** düğmesine bastığınızda geçerli olur. LDAP veya OpenID Connect üzerinden giriş yapan
harici bir kullanıcının burada değiştirebileceği bir parolası yoktur.

## Mevcut parola {#changePassword-currentPassword}

Kendi parolanızı değiştirdiğinizde gösterilir.

Şu anki parolanız. Alan zorunludur: Semaphore yeni parolayı belirlemeden önce bunu kontrol eder;
böylece çalınmış bir oturum veya API token'ı sizin parolanıza dönüştürülemez. Parola eşleşmezse
sunucu değişikliği reddeder.

Başka bir kullanıcının parolasını sıfırlayan bir yönetici veya kullanıcı yöneticisi bu alanı
görmez.

## Parola {#changePassword-password}

Yeni parola. Alan zorunludur. Yazdığınızı göstermek için göz simgesine tıklayın.

Semaphore parolanın yalnızca bir özetini (hash) saklar.
