(function () {
  if (/*@cc_on!@*/false || !!window.MSInputMethodContext || !!document.documentMode) {
    alert('请勿使用 IE 浏览器！');
    throw new Error('请勿使用 IE 浏览器！');
  }

  var Sys = {};
  var ua = (navigator.userAgent || '').toLowerCase();
  var s;
  if ((s = ua.match(/edg\/([\d.]+)/))) {
    Sys.edge = s[1];
  } else if ((s = ua.match(/firefox\/([\d.]+)/))) {
    Sys.firefox = s[1];
  } else if ((s = ua.match(/chrome\/([\d.]+)/))) {
    Sys.chrome = s[1];
  } else if ((s = ua.match(/opr\/([\d.]+)/) || ua.match(/opera\.([\d.]+)/))) {
    Sys.opera = s[1];
  } else if ((s = ua.match(/version\/([\d.]+).*safari/))) {
    Sys.safari = s[1];
  }

  var browsers = Object.keys(Sys);
  var browser = browsers.length ? browsers[0] : 'unknown';
  var version = browsers.length ? parseInt(String(Sys[browser]).split('.')[0], 10) : NaN;
  var message = '检测到您的 ' + browser + ' 内核版本过低，请升级您的浏览器，否则可能出现无法预料的问题！如果仍要访问，请单击确定';

  var hasModernFeatures =
    typeof Array.prototype.at === 'function' &&
    typeof window.fetch === 'function' &&
    typeof Promise === 'function';

  if (hasModernFeatures) {
    if (browser === 'unknown' || isNaN(version)) return;
    if (browser === 'safari' && version > 15) return;
    if (version > 105) return;
  }

  if (confirm(message)) return;
  throw new Error(message);
})();
