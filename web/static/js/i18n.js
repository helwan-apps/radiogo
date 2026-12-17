// Arabic / English strings, plus localized country names and numbers.
import { prefs } from './state.js';

const dict = {
  ar: {
    appName: 'راديو جو',
    world: 'كل العالم',
    worldSub: 'أشهر المحطات من كل بلدان العالم',
    favorites: 'المفضلة',
    searchCountries: 'ابحث عن دولة',
    searchStations: 'ابحث عن محطة',
    sortBy: 'ترتيب المحطات',
    sortVotes: 'الأعلى تقييمًا',
    sortClicks: 'الأكثر استماعًا',
    sortName: 'الاسم',
    sortBitrate: 'جودة الصوت',
    loadMore: 'عرض المزيد',
    empty: 'لا توجد محطات مطابقة. جرّب كلمة بحث أخرى.',
    emptyFav: 'لم تضف أي محطة للمفضلة بعد. اضغط على القلب بجوار أي محطة لإضافتها.',
    noCountries: 'لا توجد دولة بهذا الاسم.',
    errorLoad: 'تعذّر الاتصال بدليل المحطات. تأكد من اتصالك بالإنترنت.',
    retry: 'حاول مرة أخرى',
    nothingPlaying: 'اختر محطة لتبدأ الاستماع',
    connecting: 'جارٍ الاتصال بالمحطة…',
    streamError: 'هذه المحطة لا تعمل الآن. جرّب محطة أخرى.',
    play: 'تشغيل',
    pause: 'إيقاف مؤقت',
    mute: 'كتم الصوت',
    unmute: 'إلغاء الكتم',
    volume: 'مستوى الصوت',
    addFav: 'أضف إلى المفضلة',
    removeFav: 'احذف من المفضلة',
    menu: 'القائمة',
    switchLang: 'تغيير اللغة',
    otherLang: 'English',
    stationCount: (n) => `${n} محطة`,
    resultsFor: (q) => `نتائج البحث عن «${q}»`,
  },
  en: {
    appName: 'RadioGo',
    world: 'Whole world',
    worldSub: 'Top stations from every country',
    favorites: 'Favorites',
    searchCountries: 'Find a country',
    searchStations: 'Find a station',
    sortBy: 'Sort stations',
    sortVotes: 'Top rated',
    sortClicks: 'Most listened',
    sortName: 'Name',
    sortBitrate: 'Audio quality',
    loadMore: 'Show more',
    empty: 'No stations match. Try a different search.',
    emptyFav: 'No favorites yet. Tap the heart next to any station to save it.',
    noCountries: 'No country with that name.',
    errorLoad: 'Could not reach the station directory. Check your internet connection.',
    retry: 'Try again',
    nothingPlaying: 'Pick a station to start listening',
    connecting: 'Connecting to the station…',
    streamError: 'This station is not working right now. Try another one.',
    play: 'Play',
    pause: 'Pause',
    mute: 'Mute',
    unmute: 'Unmute',
    volume: 'Volume',
    addFav: 'Add to favorites',
    removeFav: 'Remove from favorites',
    menu: 'Menu',
    switchLang: 'Change language',
    otherLang: 'العربية',
    stationCount: (n) => `${n} stations`,
    resultsFor: (q) => `Results for “${q}”`,
  },
};

let lang = prefs.get('lang', 'ar');
if (!dict[lang]) lang = 'ar';

const subscribers = [];
const regionNames = {};

export const getLang = () => lang;

/** Translate a key; entries may be functions of the arguments. */
export function t(key, ...args) {
  const entry = dict[lang][key] ?? dict.en[key] ?? key;
  return typeof entry === 'function' ? entry(...args) : entry;
}

export function fmt(n) {
  return new Intl.NumberFormat(lang === 'ar' ? 'ar-EG' : 'en').format(n);
}

export function countryName(code, fallback) {
  try {
    regionNames[lang] ??= new Intl.DisplayNames([lang], { type: 'region' });
    return regionNames[lang].of(code) || fallback;
  } catch {
    return fallback;
  }
}

export function flag(code) {
  if (!/^[A-Za-z]{2}$/.test(code)) return '🏳️';
  return String.fromCodePoint(...[...code.toUpperCase()].map((c) => 0x1f1e6 + c.charCodeAt(0) - 65));
}

/** Apply the current language to every element carrying a data-i18n* attribute. */
export function applyStatic() {
  document.documentElement.lang = lang;
  document.documentElement.dir = lang === 'ar' ? 'rtl' : 'ltr';
  document.title = t('appName');

  document.querySelectorAll('[data-i18n]').forEach((el) => (el.textContent = t(el.dataset.i18n)));
  document.querySelectorAll('[data-i18n-placeholder]').forEach((el) =>
    el.setAttribute('placeholder', t(el.dataset.i18nPlaceholder)));
  document.querySelectorAll('[data-i18n-aria]').forEach((el) => {
    const label = t(el.dataset.i18nAria);
    el.setAttribute('aria-label', label);
    el.setAttribute('title', label);
  });
  const btn = document.getElementById('btn-lang');
  if (btn) btn.textContent = t('otherLang');
}

export function onLangChange(fn) {
  subscribers.push(fn);
}

export function toggleLang() {
  lang = lang === 'ar' ? 'en' : 'ar';
  prefs.set('lang', lang);
  applyStatic();
  subscribers.forEach((fn) => fn(lang));
}
