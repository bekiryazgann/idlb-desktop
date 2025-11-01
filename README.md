İstanbul Diagnostic License Bridge

### Kurulum
1. setup dosyası yönetici olarak çalıştırılır
2. panel üzerinden alınan lisans anahtarı ilgili alana girilir
3. ilgili pathler kurulduktan sonra kurulum ekranı kapatılır
4. powershell yönetici olarak çalıştırılır ve şu konuam gidilir. 
   1. ``C:\\Program Files\IDLB``
5. konumda şu komut çalıştırılır
   1. ``.\idlb-agent.exe install``
6. ``Win+R`` ve `gpedit.msc` açılır
7. `Bilgisayar Yapılandırması` > `Windows Ayarları` > `Güvenlik Ayarları` > `Yerel İlkeler` > `Güvenlik Seçenekleri`
   1. ``Hesaplar: Yerel hesabın boş parola kullanmasını yalnızca konsol outurmuyla sınırla`` devre dışırı bırakılır
8. ``Win+R`` ve `services.msc` açılır
   1. ``IDLB Agent License Service`` bulunup sağ clik `özellikler`, `oturum açma`, `aşağıdaki hesap`, `Gözat`, `Gelişmiş`, `Şimdi Bul` ile aktif kullanıcı seçilir.
   2. geri gelindikten sonra ``oturum açma`` sekmesinde parola boş bırakılır
   3. Uygulanıp çıkılır
9. ``IDLB Agent License Service`` sağ click ile çalıştırılır. 