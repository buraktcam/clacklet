<div align="center">

<img src="docs/logo.png" width="96" alt="Clacklet logosu">

# clacklet

**by buto**

**Yayında bastığın tuşlar, izleyicinin ekranında.**

Sade, hafif ve sadece senin seçtiğin tuşları gösteren bir yayın overlay'i.

<img src="docs/overlay.png" width="560" alt="Clacklet overlay'i: W, D ve Space basılı">

</div>

---

## Clacklet ne demek?

İngilizcede *clack*, mekanik bir klavyenin tuşa basınca çıkardığı o tok "klak" sesi. Sonundaki *-let* ise "küçük" demek. Yani Clacklet, ekranının köşesinde duran **küçük bir klak**: her basışında izleyiciye "şimdi buna bastı" diyen sessiz bir arkadaş.

## Neden yaptık?

Yayın izlerken "şu an ne yapıyor?" sorusu hep aklımızdaydı. Bir oyuncunun hareketi, zıplaması, koşmaya başladığı an... İzleyici bunları görebilse yayın çok daha anlaşılır olurdu.

Var olan araçlara baktık. Kimisi ekrana koca bir karakter çiziyordu, kimisi bütün klavyeyi gösteriyordu, kimisi OBS'te yeşil ekranla uğraştırıyordu. Biz şunu istedik:

- Ekranda **az yer kaplasın**, oyunun önüne geçmesin.
- **Sadece önemli tuşlar** görünsün, başka hiçbir şey.
- Kurması **bir dakika** sürsün.
- Ve en önemlisi: yayında yazdığın şifreler, mesajlar **asla** dışarı sızmasın.

Clacklet bu fikirden doğdu.

## Neler yapabiliyor?

<img src="docs/settings.png" width="720" alt="Clacklet ayar sayfası">

- 🎯 **İstediğin tuşu seç.** Ayar sayfasındaki klavyeden tıkla, gerisini Clacklet halletsin. Varsayılan olarak W A S D gelir.
- ⌨️ **Gerçek klavye düzeni ya da serbest yerleşim.** Tuşlar klavyedeki yerlerinde dursun ya da sürükleyip istediğin gibi diz.
- 🎨 **Kendi renklerin.** Tek bir vurgu rengi seç ya da her tuşa ayrı renk ver.
- 🧸 **Temalar.** Klasik görünümün yanında Piksel, Çıkartma ve Defter temaları var. Yazı tipleri programın içinde gelir (SIL Open Font License, `web/fonts`), internete bağlanmaz.
- ✨ **Parlama ve dalga efektleri.** Her basış hissedilsin.
- 🌙 **Boşta kalınca kenara çekilsin.** Menüdeyken ya da sohbet ederken silikleşsin veya tamamen gizlensin; ilk tuşta geri gelsin.
- 🇹🇷 **Türkçe klavyeyi tanır.** Ğ, Ü, Ş, İ, Ö, Ç tuşları doğru yerde, doğru adla görünür.
- 🪟 **Gerçek şeffaflık.** OBS'e Tarayıcı Kaynağı olarak eklenir; yeşil ekran yok, kenar kırpma yok.
- 🪶 **Tek dosya, kurulum yok.** İndir, aç, kullan.

## Gizlilik önce gelir

Tuşlarını okuyan bir programa güvenebilmen gerekir, o yüzden açık konuşalım:

- Clacklet **sadece senin seçtiğin tuşları** dinler. Diğer tuşlara dair hiçbir bilgi programın dışına çıkmaz, hiçbir yere kaydedilmez.
- Overlay sadece **senin bilgisayarında** (127.0.0.1) çalışır. İnternete bağlanmaz, veri göndermez.
- Oyunlara kod eklemez, dokunmaz. Sadece Windows'un tuş bilgisini okur.
- Çok sayıda harf tuşu seçersen ayar sayfası seni uyarır: o tuşlarla yazdıkların yayında okunabilir.
- Kodun tamamı açık. İçinde ne olduğunu herkes görebilir.

## Kurulum

1. [Releases](../../releases) sayfasından son `clacklet.exe`'yi indir ve çalıştır.
   > Windows "bilgisayarınızı korudu" uyarısı verebilir. Clacklet imzasız olduğu için bu normal: **Ek bilgi → Yine de çalıştır**.
2. Saatin yanında turuncu Clacklet ikonu belirir. **Sol tıkla**, ayar sayfası açılır.
3. Göstermek istediğin tuşları seç, rengini ve efektlerini ayarla, **Kaydet**'e bas.
4. OBS'te **Kaynaklar → + → Tarayıcı** seç:
   - URL: `http://127.0.0.1:7878/overlay`
   - Genişlik ve yükseklik: ayar sayfasının en altında yazan değer

Hepsi bu. Ayarlarda yaptığın her değişiklik OBS'e anında yansır.

<details>
<summary><b>Takıldığın bir yer mi var?</b></summary>

- **Tuşlar yanmıyor:** Oyun yönetici olarak çalışıyorsa Clacklet'i de *Yönetici olarak çalıştır* ile aç.
- **Yeni seçtiğim tuş yanmıyor:** Ayar sayfasında **Kaydet**'e bastığından emin ol.
- **Efektler kenarda kesiliyor:** OBS'teki genişlik ve yüksekliği ayar sayfasında yazan değere getir.
- **"Port kullanımda" hatası:** Exe'nin yanındaki `config.json` dosyasında `port` değerini değiştir (ör. `7879`) ve OBS'teki adresi de güncelle.
- **Bilgisayar açılınca kendiliğinden başlasın:** `Win + R` → `shell:startup` yaz, açılan klasöre exe'nin kısayolunu koy.
- **Güncelleme:** Tepsi menüsünden **Çıkış** de, yeni exe'yi eskisinin yanına koy. Ayarların korunur.
- **Anti-cheat:** Clacklet oyuna dokunmaz, ama çekirdek seviyesinde anti-cheat kullanan oyunlar (Valorant, FACEIT vb.) için garanti veremeyiz.

</details>

## Yol haritası

Clacklet'i büyütmeye devam ediyoruz. Aklımızdaki sıradaki adımlar:

- [ ] Tuşlara görsel ve simge ekleme
- [ ] Hazır temalar
- [ ] ANSI (ABD) klavye düzeni
- [ ] Arayüzün İngilizce dili
- [ ] Numpad tuşları

Bir fikrin mi var? [Issue aç](../../issues), konuşalım.

## Katkıda bulunmak

Hata bildirimi, öneri, kod: her türlü katkıya açığız.

Clacklet Go ile yazıldı ve hiçbir dış kütüphane kullanmıyor. Geliştirmeye başlamak için Go 1.24 yeterli:

```sh
go test ./...        # testler
go run . -demo       # sayfaları tarayıcıda denemek için, rastgele tuşlara basar
GOOS=windows GOARCH=amd64 go build -ldflags "-H=windowsgui" -o clacklet.exe .
```

Yeni bir sürüm etiketi (`v1.3.0` gibi) gönderildiğinde GitHub Actions exe'yi derleyip Releases sayfasına kendiliğinden ekler.

## Lisans ve marka

Kaynak kodu [MIT lisansı](LICENSE) ile açık: okuyabilir, değiştirebilir, kendi projende kullanabilirsin.

**Clacklet** adı, **buto** adı ve Clacklet logosu ise lisansa dahil değildir. Kodu çatallarsan lütfen kendi adını ve logonu kullan. Ayrıntılar: [TRADEMARKS.md](TRADEMARKS.md).

---

<div align="center">

<img src="docs/logo.png" width="32" alt="">

**clacklet** by **buto** · yayıncılar için, sevgiyle yapıldı

<sub><a href="#english">English below</a></sub>

</div>

## English

**Clacklet** (from *clack*, the sound of a mechanical key, and *-let*, "little") is a lightweight key overlay for streamers, made by **buto**. Pick the keys you want to show on a clickable keyboard (W A S D by default), keep them in their real positions or drag them anywhere, give each key its own color, and add glow, ripple and idle fade effects. Add `http://127.0.0.1:7878/overlay` to OBS as a Browser Source and you're done.

Only the keys you select are ever read. Nothing else leaves the program, nothing goes online, and the game itself is never touched. Download the latest `clacklet.exe` from [Releases](../../releases). Single file, no installer.

The code is MIT licensed. The Clacklet and buto names and the Clacklet logo are not; see [TRADEMARKS.md](TRADEMARKS.md).
