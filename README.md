# 🔗 markdown-link-checker

Bir veya daha fazla Markdown dosyasındaki linkleri çıkarıp kontrol
eden komut satırı aracı. Harici (http/https) linkler için HTTP isteği
gönderir; yerel dosya linkleri için dosya sisteminde varlık kontrolü
yapar.

## Özellikler

- 🔍 Markdown link sözdizimini (`[metin](url)`) doğru ayrıştırma
- 🌐 Harici linkler için HTTP durum kodu kontrolü (HEAD, desteklenmezse GET)
- 📁 Yerel dosya linkleri için göreceli yol çözümlemesi ile varlık kontrolü
- 🚫 Kod bloklarındaki sahte linkleri otomatik atlama
- ⚓ Anchor (`#bölüm`) ve `mailto:` linklerini otomatik filtreleme
- 🔄 Aynı harici linki birden fazla kez kontrol etmeme (önbellekleme)
- ⚡ `--skip-external` ile sadece yerel linkleri hızlıca kontrol etme
- ✅ CI için uygun exit code (kırık link varsa 1, yoksa 0)

## Kurulum

```bash
go build -o markdown-link-checker .
```

## Kullanım

```bash
# Tek dosya kontrolü
markdown-link-checker README.md

# Birden fazla dosya
markdown-link-checker docs/*.md

# Sadece yerel linkleri kontrol et (hızlı, internet gerektirmez)
markdown-link-checker README.md --skip-external

# Zaman aşımını ayarla
markdown-link-checker README.md --timeout 5
```

| Parametre | Açıklama | Varsayılan |
|---|---|---|
| `--skip-external` | Sadece yerel dosya linklerini kontrol et | kapalı |
| `--timeout` | Harici link kontrolü için zaman aşımı (saniye) | 10 |

## Örnek çıktı

```
🔗 markdown-link-checker — 1 dosyada 5 link bulundu

✓ [README.md:3] Kurulum -> kurulum.md (dosya mevcut)
✗ [README.md:4] Eski sayfa -> eski-sayfa.md (dosya bulunamadı)
✓ [README.md:12] GitHub -> https://github.com (HTTP 200)
✗ [README.md:15] Eski link -> https://example.com/eski (HTTP 404)

Toplam: 5 link, 2 kırık
```

## CI/CD entegrasyonu

```yaml
# GitHub Actions örneği
- name: Check Markdown links
  run: |
    go build -o markdown-link-checker .
    ./markdown-link-checker README.md docs/*.md
```

## Lisans

MIT


---

> Made in [discord.gg/codeshare](https://discord.gg/codeshare) · [astra-dev.com.tr](https://astra-dev.com.tr)
