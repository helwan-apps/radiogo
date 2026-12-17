# راديو جو (RadioGo)

مشغّل راديو عالمي مكتوب بلغة Go. يجلب آلاف المحطات من دليل
[radio-browser.info](https://www.radio-browser.info) ويعرضها مقسّمة حسب الدولة
في واجهة ويب أنيقة (عربي / English) تعمل محليًا على جهازك.

## الميزات
- كل دول العالم في قائمة جانبية مع عدد المحطات وأعلام الدول وأسماؤها بلغتك.
- بحث عن دولة أو محطة، وترتيب حسب التقييم أو الاستماع أو الاسم أو الجودة.
- مفضلة تُحفظ في `~/.config/radiogo/favorites.json`.
- مشغّل سفلي مع مؤشر "قرص الضبط"، التحكم بالصوت، ومفاتيح: `Space` تشغيل/إيقاف، `M` كتم.
- يدعم أزرار الوسائط في النظام (Media Session).
- بدون أي مكتبات خارجية: الـ binary واحد والواجهة مدمجة بداخله.

## التشغيل
```sh
make run                 # تشغيل للتطوير
make build && ./bin/radiogo
./bin/radiogo -open tab  # فتح في المتصفح العادي بدل نافذة التطبيق
./bin/radiogo -open none -port 9000
```

| الخيار | الوصف | الافتراضي |
|---|---|---|
| `-host` | العنوان | `127.0.0.1` |
| `-port` | المنفذ (أو `RADIOGO_PORT`) | `8787` |
| `-open` | `app` / `tab` / `none` | `app` |
| `-data-dir` | مكان حفظ المفضلة | `~/.config/radiogo` |

وضع `app` يفتح نافذة بدون شريط متصفح إذا كان Chromium/Chrome/Brave/Edge مثبّتًا،
وإلا يستخدم المتصفح الافتراضي. إغلاق النافذة لا يوقف الخادم؛ أوقفه بـ `Ctrl+C`
أو `pkill radiogo`. تشغيله مرة ثانية يعيد فتح النسخة الشغّالة.

## هيكل المشروع
```
cmd/radiogo/            نقطة الدخول (main)
internal/config/        الإعدادات والأعلام
internal/radio/         عميل radio-browser (تبديل تلقائي بين الخوادم)
internal/cache/         كاش TTL عام
internal/favorites/     حفظ المفضلة على القرص (كتابة ذرّية)
internal/server/        مسارات HTTP والـ middleware
internal/launcher/      فتح الواجهة (نافذة تطبيق / متصفح)
web/static/             الواجهة: index.html و css/ و js/ (ES modules)
packaging/              ملف .desktop
PKGBUILD  Makefile
```

## البناء كحزمة Arch Linux
```sh
make pkg                          # ينشئ الأرشيف ثم يشغّل makepkg
sudo pacman -U radiogo-*.pkg.tar.zst
```
عدّل `url` والـ `Maintainer` داخل `PKGBUILD` قبل النشر.

## اختبار
```sh
make test vet
```

## ملاحظات
- المحطات يضيفها المجتمع؛ بعضها قد يتوقف، وبعض محطات HLS لا تعمل في كل المتصفحات.
- الخطوط: تُستخدم Cairo أو Tajawal إن كانت مثبّتة (`pacman -S ttf-cairo`)، وإلا خط النظام.
