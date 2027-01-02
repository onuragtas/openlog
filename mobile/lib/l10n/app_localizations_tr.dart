// ignore: unused_import
import 'package:intl/intl.dart' as intl;
import 'app_localizations.dart';

// ignore_for_file: type=lint

/// The translations for Turkish (`tr`).
class LTr extends L {
  LTr([String locale = 'tr']) : super(locale);

  @override
  String get appTitle => 'openlog';

  @override
  String get serverNotOffered =>
      'Bu sunucu bunu henüz sunmuyor. Sunucudaki openlog güncellendiğinde gelecek.';

  @override
  String get infraSortName => 'Ad';

  @override
  String get infraSortOs => 'İşletim sistemi';

  @override
  String get infraSortCpu => 'CPU';

  @override
  String get infraSortMemory => 'Bellek';

  @override
  String get infraSortDisk => 'Disk';

  @override
  String get infraSortLoad => 'Yük';

  @override
  String get infraSortAgent => 'Agent';

  @override
  String get infraSortLastSeen => 'Son görülme';

  @override
  String get infraSortState => 'Durum';

  @override
  String get infraSortImage => 'İmaj';

  @override
  String get infraSortCompose => 'Compose';

  @override
  String get infraSortHost => 'Sunucu';

  @override
  String get infraSortStatus => 'Durum';

  @override
  String get infraSortRestarts => 'Yeniden başlatma';

  @override
  String get infraSortWorkload => 'Workload';

  @override
  String get infraSortNode => 'Node';

  @override
  String get infraSortIp => 'IP';

  @override
  String get infraSortAge => 'Yaş';

  @override
  String get infraSortCluster => 'Küme';

  @override
  String get infraSortKind => 'Tür';

  @override
  String get infraSortHealth => 'Sağlık';

  @override
  String get infraSortReplicas => 'Replika';

  @override
  String get infraSortKubelet => 'Kubelet';

  @override
  String get infraSortInstance => 'Örnek';

  @override
  String get infraSortCost => 'Maliyet';

  @override
  String get infraSortIdle => 'Atıl';

  @override
  String get infraSortService => 'Servis';

  @override
  String get infraSortEnvironment => 'Ortam';

  @override
  String get infraSortContainers => 'Container';

  @override
  String get infraSortType => 'Tür';

  @override
  String get infraSortTotal => 'Toplam';

  @override
  String get infraSortSamples => 'Örnek sayısı';

  @override
  String get infraSortAdvisory => 'Güvenlik duyurusu';

  @override
  String get infraSortSeverity => 'Önem';

  @override
  String get infraSortScore => 'CVSS';

  @override
  String get infraSortHosts => 'Sunucu';

  @override
  String get infraSortPackage => 'Paket';

  @override
  String get infraSortVersion => 'Kurulu → düzeltilmiş';

  @override
  String get infraSortEcosystem => 'Sürüm';

  @override
  String get sloStatusHealthy => 'Sağlıklı';

  @override
  String get sloStatusWarning => 'Bütçe azaldı';

  @override
  String get sloStatusExhausted => 'Bütçe tükendi';

  @override
  String get sloStatusNone => 'Veri yok';

  @override
  String sloWindowDays(int count) {
    return '$count gün';
  }

  @override
  String get sloSliAvailability => 'Erişilebilirlik';

  @override
  String get sloSliLatency => 'Gecikme';

  @override
  String get sloObjective => 'Hedef değer';

  @override
  String get sloRemaining => 'Kalan bütçe';

  @override
  String get sloBurnRate => 'Yanma hızı';

  @override
  String get sloRequests => 'İstek';

  @override
  String get sloBad => 'Başarısız istek';

  @override
  String get sloBudgetTitle => 'Hata bütçesi';

  @override
  String get sloSeriesEmpty => 'Bu pencerede henüz istek yok.';

  @override
  String get sloBudgetFull => 'Bütçe dolu';

  @override
  String get sloBudgetEmpty => 'Tükendi';

  @override
  String get sloBurnTitle => 'Yanma hızı pencereleri';

  @override
  String get sloBurnHint =>
      'Bir pencere, bütçe hem uzun hem kısa penceresinde bu katın üstünde tükeniyorsa alarm verir.';

  @override
  String get sloBurnFast => 'Hızlı (1 sa / 5 dk)';

  @override
  String get sloBurnSlow => 'Yavaş (6 sa / 30 dk)';

  @override
  String get sloBurnBreaching => 'Hızlı tükeniyor';

  @override
  String get sloBurnOk => 'Bütçe içinde';

  @override
  String get sloBurnThreshold => 'Alarm eşiği';

  @override
  String get sloBurnLong => 'Uzun pencere';

  @override
  String get sloBurnShort => 'Kısa pencere';

  @override
  String get sloCheckLatency =>
      '1 ile 600000 arasında tam sayı milisaniye girin.';

  @override
  String get sloCheckObjective => 'En az 50, 100\'den küçük bir yüzde girin.';

  @override
  String get sloCheckRequired => 'Zorunlu.';

  @override
  String sloDeleteBody(String name) {
    return '“$name” ve hata bütçesi silinir. Onu izleyen yanma hızı kuralları çalışmaz olur.';
  }

  @override
  String get sloDeleteTitle => 'SLO silinsin mi?';

  @override
  String get sloFormCreate => 'SLO oluştur';

  @override
  String get sloFormCreateTitle => 'Yeni SLO';

  @override
  String get sloFormDescription => 'Açıklama';

  @override
  String get sloFormEditTitle => 'SLO\'yu düzenle';

  @override
  String get sloFormEnvironment => 'Ortam';

  @override
  String get sloFormEnvironmentHint => 'Boş = tüm ortamlar';

  @override
  String get sloFormLatencyThreshold => 'Gecikme eşiği (ms)';

  @override
  String get sloFormName => 'Ad';

  @override
  String get sloFormNamespace => 'Namespace';

  @override
  String get sloFormNamespaceHint => 'Boş = tüm namespace\'ler';

  @override
  String get sloFormObjective => 'Hedef (%)';

  @override
  String get sloFormObjectiveHint => 'En az 50, 100\'den küçük; örneğin 99,9';

  @override
  String get sloFormSave => 'Kaydet';

  @override
  String get sloFormService => 'Servis';

  @override
  String get sloFormSliType => 'SLI';

  @override
  String get sloFormWindow => 'Yuvarlanan pencere';

  @override
  String get sloHintAvailability => 'Başarılı = hata almayan istekler.';

  @override
  String get sloHintLatency =>
      'Başarılı = eşiğin altında kalan istekler; saklı süre histogramından sayılır.';

  @override
  String get sloNew => 'Yeni SLO';

  @override
  String get jobStateOk => 'Tamam';

  @override
  String get jobStateLate => 'Gecikti';

  @override
  String get jobStateFailing => 'Başarısız';

  @override
  String get jobStateRunning => 'Çalışıyor';

  @override
  String get jobStatePaused => 'Duraklatıldı';

  @override
  String get jobStateUnknown => 'Veri yok';

  @override
  String get jobRunSuccess => 'Başarılı';

  @override
  String get jobRunFailure => 'Başarısız';

  @override
  String get jobRunMissed => 'Kaçırıldı';

  @override
  String get jobRunOverrun => 'Aşım';

  @override
  String get jobRunRunning => 'Çalışıyor';

  @override
  String jobEvery(String interval) {
    return 'her $interval';
  }

  @override
  String get jobRuns => 'Koşu (7 g)';

  @override
  String get jobFailures => 'Başarısız';

  @override
  String get jobMissed => 'Kaçırılan';

  @override
  String get jobAvg => 'Ortalama';

  @override
  String get jobMax => 'En uzun';

  @override
  String get jobNextRun => 'Sıradaki';

  @override
  String get jobPingUrl => 'Ping URL\'si';

  @override
  String get jobLastOutput => 'Son çıktı';

  @override
  String get jobRunsTitle => 'Koşular';

  @override
  String get jobRunsEmpty => 'Bu aralıkta henüz koşu yok.';

  @override
  String get jobDuration => 'Süre';

  @override
  String get jobLate => 'Gecikme';

  @override
  String get jobExit => 'Çıkış';

  @override
  String get jobCheckCron =>
      'Beş alan (dakika saat gün ay haftagünü) ya da @daily gibi bir makro girin.';

  @override
  String get jobCheckGrace => '0 ile 86400 arasında saniye girin.';

  @override
  String get jobCheckInterval => '60 ile 7776000 arasında saniye girin.';

  @override
  String get jobCheckRequired => 'Bir ad girin.';

  @override
  String get jobCheckTimeZone =>
      'Europe/Istanbul gibi bir IANA zaman dilimi girin.';

  @override
  String jobDeleteBody(String name) {
    return '“$name” için ping adresi çalışmaz olur ve kaçan çalışmalar artık fark edilmez.';
  }

  @override
  String get jobDeleteTitle => 'Monitör silinsin mi?';

  @override
  String get jobDetailCommand => 'Komut';

  @override
  String get jobDetailPingHint =>
      'Bunu crontab satırının sonuna ekleyin. \$?, kendinden önceki komutun çıkış kodudur; böylece tek satır hem işin çalıştığını hem de başarılı olup olmadığını bildirir.';

  @override
  String get jobDetailPingTitle => 'İş nasıl bildirir';

  @override
  String get jobDetailRotate => 'Yeni ping URL\'si';

  @override
  String get jobDetailSimpleCommand => 'Tek satırlık hâlini göster';

  @override
  String get jobDetailStartCommand => 'Başlangıcı da bildir';

  @override
  String get jobDetailStartHint =>
      'Başlangıcı bildirmek aşımı görünür kılar: başlayıp bitişi bildirmeyen bir koşu, hiç başlamamış bir koşuyla aynı şey değildir.';

  @override
  String get jobDetailTokenNote =>
      'URL doğası gereği açıktır — crontab\'da durur. Yetkisi yalnızca bu monitörün durumunu bildirmektir; sızarsa “Yeni ping URL\'si” ile değiştirin.';

  @override
  String get jobFormCreate => 'Monitör oluştur';

  @override
  String get jobFormCreateTitle => 'Yeni iş monitörü';

  @override
  String get jobFormCron => 'Cron ifadesi';

  @override
  String get jobFormCronHint =>
      'Beş alan (dakika saat gün ay haftagünü) ya da @daily gibi bir makro. İşi çalıştıran crontab satırının aynısı.';

  @override
  String get jobFormDescription => 'Açıklama';

  @override
  String get jobFormDescriptionHint =>
      'İşin ne yaptığı; hakkındaki alarmın yanında gösterilir.';

  @override
  String get jobFormEditTitle => 'Monitörü düzenle';

  @override
  String get jobFormEnabled => 'Bu işin bildirmesini bekle';

  @override
  String get jobFormEnabledHint =>
      'Kapatmak kaçırılan koşu denetimini durdurur; ping URL\'si çalışmaya devam eder.';

  @override
  String get jobFormGrace => 'Tolerans süresi';

  @override
  String get jobFormGraceHint =>
      'Beklenen zamandan sonra bildirimin hâlâ kabul edileceği süre; sonrasında koşu kaçırılmış sayılır.';

  @override
  String get jobFormInterval => 'En az şu sıklıkta bildirmeli';

  @override
  String get jobFormIntervalHint =>
      '60 saniye ile 90 gün arası. Sabit bir ızgaradan değil, son bildirimden itibaren ölçülür.';

  @override
  String get jobFormKind => 'Takvim türü';

  @override
  String get jobFormName => 'Ad';

  @override
  String get jobFormSave => 'Kaydet';

  @override
  String get jobFormTags => 'Etiketler';

  @override
  String get jobFormTagsHint =>
      'Virgülle ayrılır; listede monitörleri gruplar.';

  @override
  String get jobFormTimeZone => 'Zaman dilimi';

  @override
  String get jobFormTimeZoneHint =>
      'İfadenin okunacağı dilim; böylece gece çalışan iş, yaz saati değişiminde yerel saatini korur.';

  @override
  String get jobKindCron => 'Cron takvimi';

  @override
  String get jobKindHintCron =>
      'İşi başlatan crontab ifadesi; openlog her oluşumda bir bildirim bekler.';

  @override
  String get jobKindHintInterval =>
      'İş ne zaman çalışırsa çalışsın en az bu sıklıkla bildirir — bir servisin heartbeat\'i budur.';

  @override
  String get jobKindInterval => 'Heartbeat';

  @override
  String get jobNew => 'Yeni monitör';

  @override
  String get jobRotateBody =>
      'Eski adres hemen çalışmaz olur. Yenisini crontab\'a yazın, yoksa çalışmalar kaçmış sayılır.';

  @override
  String get jobRotateTitle => 'Ping adresi yenilensin mi?';

  @override
  String get vulnSeverityCritical => 'Kritik';

  @override
  String get vulnSeverityHigh => 'Yüksek';

  @override
  String get vulnSeverityMedium => 'Orta';

  @override
  String get vulnSeverityLow => 'Düşük';

  @override
  String get vulnSeverityNone => 'Derecesiz';

  @override
  String vulnFilterAll(int count) {
    return 'Tümü ($count)';
  }

  @override
  String get vulnNoFindings => 'Bu güvenlik duyurusunun açık bulgusu yok.';

  @override
  String vulnNoFix(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other:
          '$count sunucu, güvenlik duyurusunun henüz düzeltmesi olmayan bir sürümü çalıştırıyor; yükseltmek bunu çözmez.',
    );
    return '$_temp0';
  }

  @override
  String get vulnHostEmpty => 'Bu sunucuda açık paket yok.';

  @override
  String get vulnHostEmptyHint =>
      'En son envanter snapshot\'ındaki her paket, sürümünün güvenlik duyurularıyla karşılaştırıldı.';

  @override
  String get hostTabMetrics => 'Metrikler';

  @override
  String get hostTabInventory => 'Envanter';

  @override
  String get hostTabVulns => 'Güvenlik açıkları';

  @override
  String get hostChartCpu => 'Moda göre CPU kullanımı';

  @override
  String get hostChartLoad => 'Yük ortalaması';

  @override
  String get hostChartMemory => 'Duruma göre bellek kullanımı';

  @override
  String get hostChartFilesystem =>
      'Bağlama noktasına göre dosya sistemi doluluğu';

  @override
  String get hostChartDisk => 'Disk G/Ç';

  @override
  String get hostChartNetwork => 'Ağ G/Ç';

  @override
  String get hostChartBusy => 'Meşgul';

  @override
  String get hostInvNoSnapshot =>
      'Bu sunucu henüz tam bir envanter snapshot\'ı göndermedi.';

  @override
  String get hostInvEmpty => 'Envanter öğesi yok.';

  @override
  String get hostInvAll => 'Tümü';

  @override
  String get hostInvSearch => 'Anahtar veya değere göre filtrele…';

  @override
  String hostInvCount(int shown, int total) {
    return '$total öğeden $shown';
  }

  @override
  String get hostInvNoMatch => 'Filtreyle eşleşen öğe yok.';

  @override
  String get costHostTitle => 'Maliyet';

  @override
  String costHostPerHour(String value) {
    return 'saatte $value';
  }

  @override
  String costHostIdleShare(int percent) {
    return '%$percent atıl';
  }

  @override
  String get costHostNotPriced =>
      'openlog bu sunucuyu fiyatlayamadı: bulut örnek tipi ve CPU/bellek kapasitesi bildirilmemiş.';

  @override
  String get costHostFallback => 'vCPU ve bellekten tahmin';

  @override
  String get costHostOversubscribed =>
      'Container\'larının toplamı sunucunun kullandığını aştı, bu yüzden payları küçültüldü.';

  @override
  String get costHostServices => 'Bu sunucudaki servisler';

  @override
  String get costHostContainers => 'Bu sunucudaki container\'lar';

  @override
  String costHostShare(int percent) {
    return 'sunucunun %$percent\'i';
  }

  @override
  String get workloadReplicas => 'Hazır / istenen';

  @override
  String get workloadAvailable => 'Kullanılabilir';

  @override
  String get workloadUpdated => 'Güncel';

  @override
  String get workloadSucceeded => 'Başarılı';

  @override
  String get workloadFailed => 'Başarısız';

  @override
  String get workloadHpa => 'Otomatik ölçekleyici';

  @override
  String workloadHpaValue(
    String name,
    String current,
    String desired,
    String min,
    String max,
  ) {
    return '$name: $current → $desired (en az $min, en çok $max)';
  }

  @override
  String get workloadPods => 'Pod\'lar';

  @override
  String get workloadPodsEmpty =>
      'Bu zaman aralığında bu workload\'a ait pod yok.';

  @override
  String get workloadAllPods => 'Pod listesinde aç';

  @override
  String get workloadEvents => 'Olaylar';

  @override
  String get workloadEventsEmpty =>
      'Bu zaman aralığında bu workload\'a ait olay yok.';

  @override
  String get containerServicesTitle => 'APM servisleri';

  @override
  String get containerServicesEmpty =>
      'Bu aralıkta bu container\'dan bildirim yapan APM servisi yok.';

  @override
  String get ruleTypeMetricThreshold => 'Metrik eşiği';

  @override
  String get ruleTypeLogMatch => 'Log eşleşme sayısı';

  @override
  String get ruleTypeNoData => 'Veri yok';

  @override
  String get ruleTypeDiscovery => 'Keşif olayı';

  @override
  String get ruleTypeApm => 'APM';

  @override
  String get ruleTypeApmNoData => 'APM servisi sessiz';

  @override
  String get ruleTypeApmError => 'APM hata grubu';

  @override
  String get ruleTypeOql => 'OQL sorgusu';

  @override
  String get ruleTypeSloBurn => 'SLO yanma hızı';

  @override
  String get ruleTypeAnomaly => 'Temel çizgi (anomali)';

  @override
  String get ruleLastEvaluated => 'Son değerlendirme';

  @override
  String get ruleNotEvaluated => 'henüz yok';

  @override
  String get ruleNextEvaluation => 'Sonraki değerlendirme';

  @override
  String get ruleConditionTitle => 'Koşul';

  @override
  String get ruleSeriesTitle => 'Seriler';

  @override
  String get ruleSeriesEmpty => 'Henüz izlediği bir seri yok.';

  @override
  String get ruleChannels => 'Kanallar';

  @override
  String get ruleLabels => 'Etiketler';

  @override
  String get ruleRunbook => 'Runbook';

  @override
  String get ruleHistoryTitle => 'Değerlendirme geçmişi';

  @override
  String ruleHistoryHours(int hours) {
    return '$hours sa';
  }

  @override
  String get ruleHistoryEmpty => 'Bu aralıkta henüz kayıtlı değerlendirme yok.';

  @override
  String ruleHistorySummary(int count, int errors, int ms) {
    return '$count değerlendirme, $errors hata; sonuncusu $ms ms sürdü.';
  }

  @override
  String get ruleHistoryTruncated =>
      'Serilerin yalnızca bir kısmı gösteriliyor.';

  @override
  String get muteDayMon => 'Pzt';

  @override
  String get muteDayTue => 'Sal';

  @override
  String get muteDayWed => 'Çar';

  @override
  String get muteDayThu => 'Per';

  @override
  String get muteDayFri => 'Cum';

  @override
  String get muteDaySat => 'Cmt';

  @override
  String get muteDaySun => 'Paz';

  @override
  String get muteOrdinalFirst => 'İlk';

  @override
  String get muteOrdinalSecond => 'İkinci';

  @override
  String get muteOrdinalThird => 'Üçüncü';

  @override
  String get muteOrdinalFourth => 'Dördüncü';

  @override
  String get muteOrdinalLast => 'Son';

  @override
  String get muteOpEq => 'eşittir';

  @override
  String get muteOpNeq => 'eşit değildir';

  @override
  String get muteOpContains => 'içerir';

  @override
  String muteSummaryMonthday(String days) {
    return 'Her ayın $days. günü';
  }

  @override
  String muteSummaryNthDay(String ordinal, String day) {
    return 'Ayın $ordinal $day günü';
  }

  @override
  String muteSummaryNthWeekday(String ordinal) {
    return 'Ayın $ordinal iş günü';
  }

  @override
  String muteExceptionsSummary(int dates, int calendars) {
    return 'İstisnalar: $dates tarih, $calendars takvim';
  }

  @override
  String get muteEditTitle => 'Susturmayı düzenle';

  @override
  String get muteName => 'Ad';

  @override
  String get muteComment => 'Açıklama';

  @override
  String get muteRecurringToggle => 'Seçili günlerde tekrarla';

  @override
  String get muteCreate => 'Susturma oluştur';

  @override
  String get muteSave => 'Susturmayı kaydet';

  @override
  String muteCreatedBy(String email) {
    return 'Oluşturan: $email';
  }

  @override
  String get muteStarts => 'Başlangıç';

  @override
  String get muteEnds => 'Bitiş';

  @override
  String get muteWeekly => 'Haftalık';

  @override
  String get muteMonthly => 'Aylık';

  @override
  String get muteTimezone => 'Saat dilimi';

  @override
  String get muteStartTime => 'Başlangıç (yerel saat)';

  @override
  String get muteEndTime => 'Bitiş (yerel saat)';

  @override
  String get muteEndTimeHint => 'Başlangıçtan önceyse ertesi gün.';

  @override
  String get muteModeMonthday => 'Ayın günü';

  @override
  String get muteModeWeekday => 'Ayın haftanın günü';

  @override
  String get muteCustomRule => 'Özel kural';

  @override
  String get muteMonthDays => 'Ayın günleri';

  @override
  String get muteMonthDaysHint => 'Virgülle ayrılmış, 1–31; -1 ayın son günü.';

  @override
  String get muteMonthDaysInvalid =>
      '1 ile 31 veya -1 … -31 arasında günler girin.';

  @override
  String get muteAnyWeekday => 'İş günü (Pzt–Cum)';

  @override
  String get muteExceptions => 'İstisnalar';

  @override
  String get muteExceptionsHint =>
      'Bu yerel tarihlerde ve seçili tatil takvimlerinin tarihlerinde tekrar başlamaz.';

  @override
  String get muteAddException => 'Tarih ekle';

  @override
  String get muteUpcoming => 'Sonraki tekrarlar';

  @override
  String get muteUpcomingInvalid =>
      'Sonraki tekrarları görmek için takvimi tamamlayın.';

  @override
  String get muteUpcomingNone => 'Başka tekrar yok.';

  @override
  String get muteRules => 'Kurallar';

  @override
  String get muteRulesHint => 'Hiçbiri seçilmezse tüm kurallar.';

  @override
  String get muteMatchers => 'Etiket eşleştiricileri';

  @override
  String get muteAddMatcher => 'Eşleştirici ekle';

  @override
  String get muteRemoveMatcher => 'Eşleştiriciyi kaldır';

  @override
  String get mutesEdit => 'Düzenle';

  @override
  String get mutesDelete => 'Sil';

  @override
  String get mutesDetailed => 'Tüm seçeneklerle yeni susturma';

  @override
  String get mutesStatusScheduled => 'planlandı';

  @override
  String get mutesStatusEnded => 'bitti';

  @override
  String get serverTitle => 'openlog\'a bağlan';

  @override
  String get serverDescription =>
      'openlog kendi sunucunuzda çalışır. Aşağıdaki adres barındırılan kurulumdur — kendi sunucunuzu çalıştırıyorsanız onunla değiştirin.';

  @override
  String get serverAddressLabel => 'Sunucu adresi';

  @override
  String get serverContinue => 'Devam et';

  @override
  String get serverChecking => 'Kontrol ediliyor…';

  @override
  String get serverInvalidAddress => 'Bu bir adrese benzemiyor.';

  @override
  String serverUnreachable(String address) {
    return '$address adresine ulaşılamıyor. Adresi ve bağlantınızı kontrol edin.';
  }

  @override
  String get serverNotOpenlog =>
      'Bu adres yanıt verdi ama bir openlog sunucusu gibi değil.';

  @override
  String get serverChange => 'Sunucuyu değiştir';

  @override
  String get signInTitle => 'openlog\'a giriş yap';

  @override
  String get signInDescription =>
      'openlog hesabınızın e-posta adresini ve parolasını kullanın.';

  @override
  String get emailLabel => 'E-posta';

  @override
  String get emailHint => 'siz@ornek.com';

  @override
  String get passwordLabel => 'Parola';

  @override
  String get signInSubmit => 'Giriş yap';

  @override
  String get signInChecking => 'Giriş yapılıyor…';

  @override
  String get signInInvalid => 'E-posta veya parola hatalı.';

  @override
  String get signInCode => 'Kod';

  @override
  String get signInCodeHint => 'Altı rakam ya da kurtarma kodlarından biri.';

  @override
  String get signInCodeDescription =>
      'Parola doğru. Kimlik doğrulama uygulamandaki kodu gir.';

  @override
  String get signInCodeBack => 'Geri';

  @override
  String get signInCodeWrong =>
      'Yanlış kod. Her kod bir kez çalışır: bir sonrakini bekleyip yeniden dene.';

  @override
  String get signInCodeExpired =>
      'Bu giriş çok uzun sürdü ya da çok fazla yanlış kod girildi. Parolanı yeniden gir.';

  @override
  String get twoFactorTitle => 'İki adımlı giriş';

  @override
  String get twoFactorOn => 'İki adımlı giriş açık';

  @override
  String get twoFactorOff => 'İki adımlı giriş kapalı';

  @override
  String get twoFactorStateOn => 'Açık';

  @override
  String get twoFactorStateOff => 'Kapalı';

  @override
  String get twoFactorRequired => 'İki adımlı giriş zorunlu';

  @override
  String get twoFactorRetry => 'Kurdum';

  @override
  String get twoFactorDescription =>
      'openlog paroladan sonra telefonunuzdaki kimlik doğrulama uygulamasından bir kod ister. Tahmin edilen ya da sızan bir parola giriş için yetmez.';

  @override
  String get twoFactorSetUp => 'İki adımlı girişi kur';

  @override
  String get twoFactorUnavailable =>
      'Bu hesap için kullanılamıyor. Bir parola (tek oturum açmada ikinci adımı kimlik sağlayıcı ister) ve sunucuda OPENLOG_SECRETS_KEY gerekir.';

  @override
  String get twoFactorScan =>
      'Bu kodu kimlik doğrulama uygulamanızla tarayın, sonra gösterdiği altı rakamı girin.';

  @override
  String get twoFactorQrLabel => 'Kimlik doğrulama uygulaması için QR kodu';

  @override
  String get twoFactorManual => 'Ya da bu anahtarı uygulamaya yazın:';

  @override
  String get twoFactorOpenApp => 'Bu telefondaki doğrulama uygulamasını aç';

  @override
  String get twoFactorNoApp =>
      'Bu telefonda anahtarı alan bir uygulama yok. Anahtarı doğrulama uygulamanıza elle yazın.';

  @override
  String get twoFactorTurnOffBody =>
      'Bundan sonra yalnızca parolayla giriş yapılır.';

  @override
  String get twoFactorNewCodesBody => 'Elinizdeki kodlar artık çalışmaz.';

  @override
  String get twoFactorResetTitle => 'İkinci adım kaldırılsın mı?';

  @override
  String twoFactorResetBody(String email) {
    return '$email, yeniden kurana kadar yalnızca parolayla giriş yapar.';
  }

  @override
  String get twoFactorCodesLeave =>
      'Bu kodlar yalnızca şimdi gösterilir. Kaydettiyseniz kapatın.';

  @override
  String get twoFactorCode => 'Uygulamadaki kod';

  @override
  String get twoFactorTurnOn => 'Aç';

  @override
  String get twoFactorTurnOff => 'Kapat';

  @override
  String get twoFactorNewCodes => 'Yeni kurtarma kodları';

  @override
  String twoFactorCodesLeft(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count kurtarma kodu kaldı',
      one: '$count kurtarma kodu kaldı',
    );
    return '$_temp0';
  }

  @override
  String get twoFactorRecoveryTitle => 'Kurtarma kodlarınız';

  @override
  String get twoFactorRecoveryNote =>
      'Telefonunuzu kaybederseniz her biri bir kez giriş yapmanızı sağlar. Yalnızca şimdi gösterilir: güvenli bir yerde saklayın, ama o telefonda değil.';

  @override
  String get twoFactorSaved => 'Sakladım';

  @override
  String get twoFactorReset => 'Sıfırla';

  @override
  String twoFactorGate(String org, String url) {
    return '$org iki adımlı giriş istiyor. Burada ya da tarayıcıda $url adresinde Ayarlar → Güvenlik altında kurup geri dönün.';
  }

  @override
  String get signInRateLimited =>
      'Çok fazla başarısız deneme. Birkaç dakika bekleyip tekrar deneyin.';

  @override
  String get signInRequired => 'E-posta ve parola gerekli.';

  @override
  String get signInStaticMode =>
      'Bu sunucu OPENLOG_AUTH_MODE=static ile çalışıyor ve kullanıcı hesabı yok.';

  @override
  String get deviceNameLabel => 'Cihaz adı';

  @override
  String get deviceNameHelp =>
      'Oturum listenizde görünür; bu cihazı diğerlerinden ayırmanıza ve çıkış yapmanıza yarar.';

  @override
  String get deviceNameRequired => 'Cihaz adı gerekli.';

  @override
  String get signUpPrompt => 'Hesabınız yok mu?';

  @override
  String get signUpLink => 'Hesap oluştur';

  @override
  String get signUpTitle => 'openlog hesabınızı oluşturun';

  @override
  String get signUpDescription =>
      'Yeni bir organizasyon başlatın. Sahibi siz olursunuz ve ekibinizi davet edebilirsiniz.';

  @override
  String get nameLabel => 'Adınız';

  @override
  String get orgLabel => 'Organizasyon adı';

  @override
  String get orgHint => 'ör. Acme A.Ş.';

  @override
  String passwordHintMin(int min) {
    return 'En az $min karakter, e-posta adresiniz olamaz.';
  }

  @override
  String get signUpSubmit => 'Hesap oluştur';

  @override
  String get signUpSubmitting => 'Hesap oluşturuluyor…';

  @override
  String get signUpRequired => 'Organizasyon adı, e-posta ve parola gerekli.';

  @override
  String get signUpDisabled =>
      'Bu sunucuda kayıt kapalı. Organizasyonunuzun bir yöneticisinden davet isteyin.';

  @override
  String get signUpEmailTaken =>
      'Bu e-posta adresiyle bir hesap zaten var. Giriş yapın.';

  @override
  String get signUpRateLimited =>
      'Çok fazla kayıt denemesi. Daha sonra tekrar deneyin.';

  @override
  String signUpOnWeb(String address) {
    return 'Bu sunucu kayıt için CAPTCHA istiyor ve uygulama onu gösteremiyor. Hesabı bir tarayıcıda $address adresinden oluşturup buradan giriş yapın.';
  }

  @override
  String get signUpVerificationNote =>
      'Adresinizi doğrulamanız için e-postanıza bir bağlantı göndereceğiz.';

  @override
  String get haveAccount => 'Zaten hesabınız var mı?';

  @override
  String get toSignIn => 'Giriş yap';

  @override
  String homeSignedInAs(String email) {
    return '$email olarak giriş yapıldı';
  }

  @override
  String get homeOrganization => 'Organizasyon';

  @override
  String get homeRole => 'Rol';

  @override
  String get homeSignOut => 'Çıkış yap';

  @override
  String get homeNextPhase =>
      'Alarmlar, servisler ve loglar bir sonraki fazda geliyor.';

  @override
  String get homeSwitchOrganization => 'Organizasyon değiştir';

  @override
  String get roleOwner => 'Sahip';

  @override
  String get roleAdmin => 'Yönetici';

  @override
  String get roleMember => 'Üye';

  @override
  String get roleViewer => 'Görüntüleyici';

  @override
  String get roleUnknown => 'Bilinmeyen rol';

  @override
  String get retry => 'Tekrar dene';

  @override
  String get cancel => 'Vazgeç';

  @override
  String get editPickFromList => 'Listeden seç';

  @override
  String get editUnit => 'Birim';

  @override
  String recordCopyOf(String name) {
    return '$name (kopya)';
  }

  @override
  String get recordDuplicate => 'Çoğalt';

  @override
  String get recordRetry => 'Yeniden dene';

  @override
  String errorUnexpected(String detail) {
    return 'Bir şeyler ters gitti: $detail';
  }

  @override
  String get alertsTitle => 'Alarmlar';

  @override
  String get alertsEmpty => 'Açık alarm yok.';

  @override
  String get alertsEmptyHint => 'Bir kural tetiklendiği anda burada görünür.';

  @override
  String get alertsForbidden => 'Rolünüz alarmları görmeye izin vermiyor.';

  @override
  String get alertsAlreadyResolved => 'Bu alarm üstlenilmeden önce çözüldü.';

  @override
  String get alertsAcknowledge => 'Üstlen';

  @override
  String alertsAcknowledgedBy(String email) {
    return '$email üstlendi';
  }

  @override
  String get alertsAcknowledgedUnknown => 'Üstlenildi';

  @override
  String alertsCounts(int open, int acknowledged) {
    return '$open açık, $acknowledged üstlenilmiş';
  }

  @override
  String alertsResolvedRecently(int count) {
    return 'Son 7 günde $count çözüldü';
  }

  @override
  String get alertsMuted => 'Susturulmuş';

  @override
  String get alertsFlapping => 'Kararsız';

  @override
  String alertsOpened(String when) {
    return '$when açıldı';
  }

  @override
  String get severityCritical => 'Kritik';

  @override
  String get severityWarning => 'Uyarı';

  @override
  String get severityInfo => 'Bilgi';

  @override
  String get severityUnknown => 'Bilinmeyen önem';

  @override
  String get refresh => 'Yenile';

  @override
  String get justNow => 'az önce';

  @override
  String minutesAgo(int count) {
    return '$count dk önce';
  }

  @override
  String hoursAgo(int count) {
    return '$count sa önce';
  }

  @override
  String daysAgo(int count) {
    return '$count gün önce';
  }

  @override
  String get navAlerts => 'Alarmlar';

  @override
  String get navLogs => 'Loglar';

  @override
  String get servicesEmpty => 'Son bir saatte hiçbir servis bildirim yapmadı.';

  @override
  String get servicesSearch => 'Servis ara';

  @override
  String get servicesForbidden => 'Rolünüz servisleri görmeye izin vermiyor.';

  @override
  String get svcThroughput => 'ist/dk';

  @override
  String get svcErrorRate => 'hata';

  @override
  String get svcP95 => 'p95';

  @override
  String get svcApdex => 'Apdex';

  @override
  String get svcNoData => '—';

  @override
  String get logsEmpty => 'Eşleşen log kaydı yok.';

  @override
  String get logsSearch => 'Mesaj içinde ara';

  @override
  String get logsForbidden => 'Rolünüz logları görmeye izin vermiyor.';

  @override
  String get logsSeverity => 'Önem';

  @override
  String get logsSeverityAll => 'Hepsi';

  @override
  String get logsNoService => 'servis yok';

  @override
  String get navDashboards => 'Panolar';

  @override
  String get dashboardsEmpty => 'Henüz pano yok.';

  @override
  String get dashboardsSearch => 'Pano ara';

  @override
  String get dashboardsForbidden => 'Rolünüz panoları görmeye izin vermiyor.';

  @override
  String dashboardWidgets(int count, int pages) {
    return '$pages sayfada $count bileşen';
  }

  @override
  String get dashboardNoQuery => 'Çalıştırılacak sorgu yok';

  @override
  String get dashboardWidgetFailed => 'Bu bileşenin sorgusu yanıt vermedi.';

  @override
  String get dashboardLoading => 'Sorgular çalışıyor…';

  @override
  String get navApm => 'APM';

  @override
  String get navOperator => 'Operatör';

  @override
  String get navSignOutEverywhere => 'Her yerden çıkış yap (IdP)';

  @override
  String get navSettings => 'Ayarlar';

  @override
  String get navMain => 'Ana gezinme';

  @override
  String get settingsAccount => 'Hesap';

  @override
  String get closeMenu => 'Menüyü kapat';

  @override
  String get navHosts => 'Sunucular';

  @override
  String get navContainers => 'Container\'lar';

  @override
  String get navKubernetes => 'Kubernetes';

  @override
  String get navDatabases => 'Veritabanları';

  @override
  String get navSlos => 'SLO\'lar';

  @override
  String get navSynthetics => 'Sentetik izleme';

  @override
  String get navJobs => 'İş izleme';

  @override
  String get navVulnerabilities => 'Güvenlik açıkları';

  @override
  String get sectionForbidden => 'Rolünüz bu bölümü görmeye izin vermiyor.';

  @override
  String get sectionSearch => 'Ara';

  @override
  String get hostsEmpty => 'Bildirim yapan sunucu yok.';

  @override
  String get containersEmpty => 'Bildirim yapan container yok.';

  @override
  String get podsEmpty => 'Pod bulunamadı.';

  @override
  String get databasesEmpty =>
      'Henüz sorgu istatistiği gönderen veritabanı yok. Veritabanı sunucusundaki infra agent\'ta sorgu izlemeyi açıp (config.yaml) yeniden başlatın:\nintegrations.postgresql.query_stats.enabled: true';

  @override
  String get slosEmpty => 'Tanımlı SLO yok.';

  @override
  String get syntheticsEmpty => 'Tanımlı sentetik kontrol yok.';

  @override
  String get jobsEmpty => 'Tanımlı iş izleyici yok.';

  @override
  String get vulnerabilitiesEmpty => 'Güvenlik açığı bulunamadı.';

  @override
  String get statCpu => 'CPU';

  @override
  String get statMemory => 'Bellek';

  @override
  String get statDisk => 'Disk';

  @override
  String get statRestarts => 'yeniden başlatma';

  @override
  String get statUptime => 'çalışma';

  @override
  String get statRuns => 'koşu';

  @override
  String get statFailures => 'hata';

  @override
  String get statBudget => 'kalan bütçe';

  @override
  String get statObjective => 'hedef';

  @override
  String get statScore => 'skor';

  @override
  String get statHosts => 'sunucu';

  @override
  String get statCalls => 'çağrı';

  @override
  String get stateDisabled => 'Kapalı';

  @override
  String get stateNotReporting => 'Bildirim yok';

  @override
  String get stateReady => 'Hazır';

  @override
  String get sloMet => 'Karşılandı';

  @override
  String get sloBreached => 'Aşıldı';

  @override
  String get detailGone => 'Bu kayıt artık sunucuda yok.';

  @override
  String get incidentTimeline => 'Zaman çizelgesi';

  @override
  String get incidentNoEvents => 'Bu olayla ilgili henüz bir şey olmadı.';

  @override
  String get incidentDeliveries => 'Bildirimler';

  @override
  String get incidentNoDeliveries => 'Bu olay için bir bildirim gönderilmedi.';

  @override
  String get incidentLabels => 'Etiketler';

  @override
  String get incidentValue => 'Değer';

  @override
  String get incidentThreshold => 'Eşik';

  @override
  String incidentOpenService(String name) {
    return '$name servisini aç';
  }

  @override
  String get incidentResolve => 'Çöz';

  @override
  String get incidentResolveHint =>
      'Eşiği aşmaya devam eden bir seri yeni bir olay açar; bu bir susturma değildir.';

  @override
  String incidentResolvedBy(String email) {
    return '$email çözdü';
  }

  @override
  String incidentResolved(String when) {
    return '$when çözüldü';
  }

  @override
  String get incidentNote => 'Not ekle';

  @override
  String get incidentNoteHint => 'Ne buldunuz';

  @override
  String get incidentNoteSend => 'Gönder';

  @override
  String get incidentEventOpened => 'Açıldı';

  @override
  String get incidentEventChanged => 'Değişti';

  @override
  String get incidentEventFlapping => 'Kararsız';

  @override
  String get incidentEventAcknowledged => 'Üstlenildi';

  @override
  String get incidentEventNote => 'Not';

  @override
  String get incidentEventRenotified => 'Yeniden bildirildi';

  @override
  String get incidentEventResolved => 'Çözüldü';

  @override
  String get incidentEventDelivered => 'Bildirim iletildi';

  @override
  String get incidentEventFailed => 'Bildirim başarısız';

  @override
  String get incidentEventSuppressed => 'Bildirim bastırıldı';

  @override
  String get incidentEventMuted => 'Bildirim sessize alındı';

  @override
  String get incidentEventUnknown => 'Uygulamanın tanımadığı olay';

  @override
  String get serviceSignals => 'Altın sinyaller';

  @override
  String get serviceRequests => 'İstekler';

  @override
  String get serviceErrors => 'Hatalar';

  @override
  String get serviceLatency => 'Gecikme';

  @override
  String get serviceNoData => 'Bu servis bu aralıkta hiç rapor etmedi.';

  @override
  String get serviceThroughputChart => 'Dakikadaki istek';

  @override
  String get serviceErrorRateChart => 'Hata oranı';

  @override
  String get deliveryPending => 'Beklemede';

  @override
  String get deliverySending => 'Gönderiliyor';

  @override
  String get deliveryDelivered => 'İletildi';

  @override
  String get deliveryFailed => 'Başarısız';

  @override
  String get deliverySuppressed => 'Bastırıldı';

  @override
  String get deliveryUnknown => 'Bilinmeyen durum';

  @override
  String deliveryAttempts(int count) {
    return '$count deneme';
  }

  @override
  String get serviceTabOverview => 'Genel bakış';

  @override
  String get serviceTabErrors => 'Hatalar';

  @override
  String get errorsEmpty => 'Bu süzgeçle hata yok.';

  @override
  String errorsOccurrences(int count) {
    return '$count kez';
  }

  @override
  String errorsLastSeen(String when) {
    return 'son $when';
  }

  @override
  String get errorStatusUnresolved => 'Çözülmedi';

  @override
  String get errorStatusResolved => 'Çözüldü';

  @override
  String get errorStatusIgnored => 'Yoksayıldı';

  @override
  String get errorStatusUnknown => 'Bilinmeyen durum';

  @override
  String get errorsNoTrace => 'Bu hata için trace saklanmamış.';

  @override
  String get errorsTruncated =>
      'Eşleşen grupların tamamı değil; süzgeci daraltın.';

  @override
  String get traceTitle => 'İz';

  @override
  String traceSpans(int count) {
    return '$count span';
  }

  @override
  String get traceEmpty => 'Bu izde span yok.';

  @override
  String get traceRoot => 'kök';

  @override
  String get navQuery => 'Sorgu';

  @override
  String get queryHint => 'SELECT count(*) FROM logs SINCE 1 hour ago';

  @override
  String get queryRun => 'Çalıştır';

  @override
  String get queryEmpty => 'Bir sorgu yazıp Çalıştır\'a basın.';

  @override
  String get queryForbidden => 'Rolünüz sorgu çalıştırmaya izin vermiyor.';

  @override
  String queryRejected(String detail) {
    return 'Sunucu bunu çalıştırmadı: $detail';
  }

  @override
  String queryMeta(int rows, int ms) {
    return '$rows satır okundu, $ms ms';
  }

  @override
  String get queryRecent => 'Son sorgular';

  @override
  String get queryTruncated => 'Yanıt sunucunun sınırıyla kısaldı.';

  @override
  String get navTraces => 'Trace\'ler';

  @override
  String get tracesEmpty => 'Bu aralıkta izlenmiş istek yok.';

  @override
  String get tracesNewest => 'En yeni';

  @override
  String get tracesSlowest => 'En yavaş';

  @override
  String get tracesError => 'hata';

  @override
  String get navMetrics => 'Metrikler';

  @override
  String get metricsEmpty => 'Bu aralıkta rapor eden metrik yok.';

  @override
  String metricSeriesCount(int count) {
    return '$count seri';
  }

  @override
  String metricNoChart(String detail) {
    return 'Seri çizilemedi: $detail';
  }

  @override
  String get metricNoPoints => 'Bu metriğin bu aralıkta noktası yok.';

  @override
  String get metricAttributes => 'Öznitelikler';

  @override
  String get metricResourceKeys => 'Kaynak anahtarları';

  @override
  String get metricTruncated => 'Grafiğin gösterdiğinden fazla seri var.';

  @override
  String metricOneSeries(int count) {
    return '$count serinin biri.';
  }

  @override
  String get navRum => 'Web (RUM)';

  @override
  String get rumEmpty => 'Bu aralıkta rapor eden tarayıcı uygulaması yok.';

  @override
  String get rumViews => 'Sayfa görüntüleme';

  @override
  String get rumSessions => 'Oturum';

  @override
  String get rumErrors => 'Hata';

  @override
  String get rumAvgLoad => 'Ortalama yükleme';

  @override
  String get rumVitals => 'Temel Web Verileri';

  @override
  String get rumVitalGood => 'iyi';

  @override
  String get rumVitalNeedsImprovement => 'iyileştirilmeli';

  @override
  String get rumVitalPoor => 'kötü';

  @override
  String get rumVitalNoData => 'ölçüm yok';

  @override
  String rumVitalShare(int percent) {
    return '%$percent iyi';
  }

  @override
  String get rumNoPoints => 'Bu aralıkta sayfa görüntüleme yok.';

  @override
  String get navCosts => 'Maliyet';

  @override
  String get costsOff => 'Bu kurulum maliyet tahmini yapmıyor.';

  @override
  String get costsTotal => 'Toplam';

  @override
  String get costsPerHour => 'Saatlik';

  @override
  String get costsIdle => 'Atıl';

  @override
  String get costsHosts => 'Sunucu';

  @override
  String costsEstimate(String updated, String note) {
    return 'Fatura değil, fiyat tablosundan tahmin. Fiyatlar $updated tarihinde toplandı. $note';
  }

  @override
  String costsUnpriced(int count) {
    return '$count sunucunun fiyatı yok.';
  }

  @override
  String get costsHostsTitle => 'En pahalı sunucular';

  @override
  String costsUsed(int percent) {
    return '%$percent kullanımda';
  }

  @override
  String get costsNoPrice => 'fiyat yok';

  @override
  String costsMoreHosts(int count) {
    return 've $count tane daha';
  }

  @override
  String get navInventory => 'Envanter arama';

  @override
  String get inventoryEmpty => 'Bu kategoride eşleşen yok.';

  @override
  String get inventoryHint =>
      'Tüm sunucularda öğe bulun — ör. hangi sunucularda openssl var?';

  @override
  String get inventoryCategory => 'Kategori';

  @override
  String get inventorySearch => 'Anahtar içerir';

  @override
  String get invOs => 'İşletim sistemi';

  @override
  String get invHardware => 'Donanım';

  @override
  String get invPackage => 'Paketler';

  @override
  String get invProcess => 'Süreçler';

  @override
  String get invListeningPort => 'Dinlenen portlar';

  @override
  String get invSystemdUnit => 'systemd birimleri';

  @override
  String get invKernelModule => 'Çekirdek modülleri';

  @override
  String get invNetworkInterface => 'Ağ arayüzleri';

  @override
  String get invMount => 'Bağlama noktaları';

  @override
  String get invUser => 'Kullanıcılar';

  @override
  String get invLaunchdService => 'launchd servisleri';

  @override
  String get invWindowsService => 'Windows servisleri';

  @override
  String get invDiscoveredService => 'Keşfedilen servisler';

  @override
  String get navFleet => 'Agent\'lar';

  @override
  String get fleetEmpty => 'Rapor eden agent yok.';

  @override
  String get fleetAgents => 'Agent';

  @override
  String get fleetOutdated => 'Eski';

  @override
  String get fleetInProgress => 'Güncelleniyor';

  @override
  String get fleetFailed => 'Başarısız';

  @override
  String fleetLatest(String version) {
    return 'En yeni $version';
  }

  @override
  String get identityTitle => 'Sunucu kimliği';

  @override
  String get identityModeOff => 'Kapalı: imzalar denetlenmiyor.';

  @override
  String get identityModeObserve =>
      'Gözlem: imzalar denetleniyor ve sayılıyor, hiçbir veri reddedilmiyor.';

  @override
  String get identityModeEnforce =>
      'Zorunlu: anahtarı olan bir sunucunun verisi kendi imzasını gerektiriyor.';

  @override
  String identityWaitingShort(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count sunucunun anahtarı karar bekliyor',
      one: '$count sunucunun anahtarı karar bekliyor',
    );
    return '$_temp0';
  }

  @override
  String get identityActive => 'Anahtarlı';

  @override
  String get identityPending => 'Bekleyen';

  @override
  String get identityFailing => 'Geçemeyen';

  @override
  String get identityRevoked => 'İptal edilen';

  @override
  String get identityUnapproved => 'Parola almayan';

  @override
  String get identityPasswordsSent =>
      'Entegrasyon parolaları bu sunucuya gönderiliyor.';

  @override
  String get identityPasswordsWithheld =>
      'Gönderilmiyor: önce birinin bu sunucuyu onaylaması gerekiyor. Makinede sudo openlog-infra-agent -identity çalıştırıp parmak izini karşılaştırın.';

  @override
  String get identityUnenrolled => 'Anahtarsız';

  @override
  String get identityAll => 'Tümü';

  @override
  String get identityDescription =>
      'Her infra agent gönderdiğini makineden hiç çıkmayan bir anahtarla imzalar. openlog sunucuyu gördüğü ilk anahtara bağlar; çalınmış bir lisans anahtarı o sunucu adına konuşmaya yetmez.';

  @override
  String get identityMode => 'Mod';

  @override
  String get identityModesOff => 'Kapalı';

  @override
  String get identityModesObserve => 'Gözlem';

  @override
  String get identityModesEnforce => 'Zorunlu';

  @override
  String get identityModeHelpOff =>
      'İmzalar denetlenmez, yeni sunuculara anahtar bağlanmaz.';

  @override
  String get identityModeHelpObserve =>
      'İmzalar denetlenir ve sorunlar aşağıda sayılır. Hiçbir veri reddedilmez.';

  @override
  String get identityModeHelpEnforce =>
      'Anahtarı olan bir sunucunun metrikleri, envanteri ve logları yalnızca kendi imzasıyla kabul edilir. Uygulama trace\'leri, metrikleri ve logları etkilenmez.';

  @override
  String get identitySaveMode => 'Modu değiştir';

  @override
  String get identitySaveModeConfirmOff => 'Kapat';

  @override
  String get identitySaveModeConfirmObserve => 'Gözleme al';

  @override
  String get identitySaveModeConfirmEnforce => 'Şimdi zorunlu yap';

  @override
  String identityEnforceWarning(String failing, String pending) {
    return 'Son 24 saatte denetimi geçemeyen sunucu: $failing. Anahtarı karar bekleyen sunucu: $pending. Zorunlu moda geçtiğiniz anda bu tür veri reddedilir; önce bunlara bakın.';
  }

  @override
  String get identityBound => 'Bağlandı';

  @override
  String get identityFirstUse => 'ilk kullanımda';

  @override
  String identityApprovedBy(String email) {
    return '$email onayladı';
  }

  @override
  String get identityRevokedAt => 'İptal edildi';

  @override
  String get identityOtherKeysHint =>
      'Makinede sudo openlog-infra-agent -identity çalıştırıp parmak izini karşılaştırın. Yalnızca aynıysa onaylayın.';

  @override
  String get identityApprove => 'Onayla';

  @override
  String get identityApproveHost => 'Sunucuyu onayla';

  @override
  String get identityApproveConfirm => 'Parmak izi aynı, onayla';

  @override
  String get identityReject => 'Reddet';

  @override
  String get identityRejectConfirm => 'Bu anahtarı reddet';

  @override
  String get identityRevoke => 'Anahtarı iptal et';

  @override
  String get identityRevokeConfirm => 'Bu anahtarı artık kabul etme';

  @override
  String get identityForget => 'Sunucuyu unut';

  @override
  String get identityForgetConfirm => 'Unut: sonraki anahtar bağlanır';

  @override
  String get identityEmpty => 'Eşleşen sunucu yok.';

  @override
  String get identityEmptyPending => 'Karar bekleyen anahtar yok.';

  @override
  String get identitySearch => 'Sunucu adı ya da id\'si';

  @override
  String get identityVerdictOff => 'Denetlenmiyor';

  @override
  String get identityVerdictNone => 'Doğrulanmamış';

  @override
  String get identityVerdictPending => 'Anahtar bekliyor';

  @override
  String get identityVerdictRevoked => 'Anahtar iptal';

  @override
  String get identityVerdictFailing => 'Denetimi geçemeyen veri';

  @override
  String get identityVerdictVerified => 'Doğrulandı';

  @override
  String get identityVerdictWaiting => 'Henüz görülmedi';

  @override
  String get identityExplainOff => 'Bu organizasyonda sunucu kimliği kapalı.';

  @override
  String get identityExplainNone =>
      'Bu sunucuya bağlı anahtar yok. Agent\'ı eski ya da yapılandırmasında host.identity kapalı.';

  @override
  String get identityExplainPending =>
      'Bu host id\'si için başka bir anahtar imza atıyor. Yeniden kurulmuş bir makine, bir klon ya da başka biri olabilir: onaylamadan önce parmak izini karşılaştırın.';

  @override
  String get identityExplainRevoked =>
      'Bu sunucunun anahtarı iptal edildi. Başka bir anahtar onay ister.';

  @override
  String get identityExplainFailing =>
      'Son 24 saatte bu sunucuyu adlandıran bazı veriler denetimi geçemedi.';

  @override
  String get identityExplainVerified =>
      'Bu sunucunun agent\'ı verisini imzalıyor ve imzalar anahtarıyla eşleşiyor.';

  @override
  String get identityExplainWaiting =>
      'Anahtar kabul edildi, o zamandan beri kullanılmadı.';

  @override
  String get identityFingerprint => 'Anahtar parmak izi';

  @override
  String identityLastVerified(String when) {
    return 'Son doğrulama $when';
  }

  @override
  String get identityNeverVerified => 'Hiç doğrulanmadı';

  @override
  String get identityOtherKeys => 'Bu sunucu için imza atan diğer anahtarlar';

  @override
  String get identityKeyPending => 'Bekliyor';

  @override
  String get identityKeyRejected => 'Reddedildi';

  @override
  String get identityKeyReplaced => 'Önceki anahtar';

  @override
  String get identityFailures => 'Geçemeyen denetimler';

  @override
  String identityRequests(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count istek',
      one: '$count istek',
    );
    return '$_temp0';
  }

  @override
  String get identityReasonUnsigned => 'İmzasız sunucu verisi';

  @override
  String get identityReasonKeyMismatch => 'Başka bir anahtarla imzalanmış';

  @override
  String get identityReasonRevoked => 'İptal edilen anahtarla imzalanmış';

  @override
  String get identityReasonBadSignature => 'İmza istekle eşleşmiyor';

  @override
  String get identityReasonReplay => 'Aynı istek iki kez geldi';

  @override
  String get identityReasonClockSkew =>
      'Sunucunun saati 5 dakikadan fazla sapmış';

  @override
  String get identityReasonPayloadMismatch =>
      'Veri, imzadakinden başka bir sunucuyu adlandırıyor';

  @override
  String get fleetNoCatalog =>
      'Sürüm kataloğu yok; sunucu en yenisinin hangisi olduğunu bilemiyor.';

  @override
  String get fleetUnsupported => 'desteklenmiyor';

  @override
  String fleetStatePrefix(String state) {
    return 'güncelleme $state';
  }

  @override
  String get fleetStateIdle => 'boşta';

  @override
  String get fleetStateDownloading => 'indiriliyor';

  @override
  String get fleetStateVerifying => 'doğrulanıyor';

  @override
  String get fleetStateStaged => 'hazır';

  @override
  String get fleetStateRestarting => 'yeniden başlıyor';

  @override
  String get fleetStateConfirming => 'onaylanıyor';

  @override
  String get fleetStateSucceeded => 'başarılı';

  @override
  String get fleetStateFailed => 'başarısız';

  @override
  String get fleetStateRolledBack => 'geri alındı';

  @override
  String get fleetHostsVersion => 'Sürüm';

  @override
  String get fleetHostsAllVersions => 'Tüm sürümler';

  @override
  String get fleetHostsState => 'Güncelleme durumu';

  @override
  String get fleetHostsAllStates => 'Tüm durumlar';

  @override
  String get fleetHostsColumnsInstall => 'Kurulum';

  @override
  String get fleetHostsColumnsStatus => 'Sonraki güncelleme';

  @override
  String get fleetHostsColumnsOverride => 'İstisna';

  @override
  String get fleetHostsColumnsLastSync => 'Son eşitleme';

  @override
  String get fleetHostsNotCapable => 'Elle güncelleme';

  @override
  String get fleetHostsHold => 'Beklet';

  @override
  String get fleetHostsPin => 'Sabitle';

  @override
  String get fleetPinTitle => 'Bu sunucunun sabitleneceği sürüm';

  @override
  String get fleetHostsPinSave => 'Sabitle';

  @override
  String get fleetHostsClear => 'İstisnayı kaldır';

  @override
  String get fleetHostsHeld => 'Bekletiliyor';

  @override
  String fleetHostsPinnedTo(String version) {
    return '$version sürümüne sabit';
  }

  @override
  String fleetHostsError(String message) {
    return 'Hata: $message';
  }

  @override
  String get fleetHostsPhpNone => 'PHP bulunamadı';

  @override
  String get fleetHostsPhpNotReported => 'Bu agent sürümü raporlamıyor';

  @override
  String fleetHostsPhpRuntime(String bin, String version) {
    return '$bin: PHP $version';
  }

  @override
  String get fleetHostsPhpLoaded => 'openlog yüklü';

  @override
  String get fleetHostsPhpNotLoaded => 'yüklü değil';

  @override
  String get fleetHostsPhpUnsupported => 'modül yok';

  @override
  String get fleetHostsPhpExcluded => 'hariç';

  @override
  String fleetHostsPhpInstalled(String version) {
    return 'PHP agent $version';
  }

  @override
  String get fleetHostsPhpFollowPolicy => 'Politikayı izle';

  @override
  String get fleetHostsPhpForceAuto => 'Bu sunucuda etkinleştir';

  @override
  String get fleetHostsPhpForceManual => 'Bu sunucuda elle';

  @override
  String get fleetHostsPhpForceOff => 'Bu sunucuda kapat';

  @override
  String get fleetHostsJavaNotReported => 'Bu agent sürümü raporlamıyor';

  @override
  String get fleetHostsJavaNoJvms => 'JVM yok';

  @override
  String fleetHostsJavaInstalled(String version) {
    return 'Java agent $version';
  }

  @override
  String fleetHostsJavaRestartPending(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count yeniden başlatma bekliyor',
      one: '$count yeniden başlatma bekliyor',
    );
    return '$_temp0';
  }

  @override
  String get fleetHostsJavaFollowPolicy => 'Politikayı izle';

  @override
  String get fleetHostsJavaForceAuto => 'Bu sunucuda güncelle';

  @override
  String get fleetHostsJavaForceManual => 'Bu sunucuda elle';

  @override
  String get fleetHostsJavaForceOff => 'Bu sunucuda kaldır';

  @override
  String fleetPhpStatusOffer(String version) {
    return '$version kuruluyor';
  }

  @override
  String get fleetPhpStatusUpToDate => 'Güncel';

  @override
  String get fleetPhpStatusModeOff => 'Kapalı';

  @override
  String get fleetPhpStatusManual => 'Elle';

  @override
  String get fleetPhpStatusNotReported => 'Raporlanmıyor';

  @override
  String get fleetPhpStatusNotCapable => 'Kurulamaz';

  @override
  String get fleetPhpStatusManagedElsewhere => 'Paketle kurulmuş';

  @override
  String get fleetPhpStatusNoPhp => 'Desteklenen PHP yok';

  @override
  String get fleetPhpStatusInvalidVersion => 'Bilinmeyen agent sürümü';

  @override
  String get fleetPhpStatusNoCatalog => 'Sürüm kataloğu yok';

  @override
  String get fleetPhpStatusTargetUnavailable => 'Sürüm bulunamadı';

  @override
  String get fleetPhpStatusNoArtifact => 'Platform için derleme yok';

  @override
  String get fleetPhpStatusAlreadyFailed => 'Geri döndü';

  @override
  String get fleetPhpStatusNotInWave => 'Sonraki dalgada';

  @override
  String get fleetPhpStatusOutsideWindow => 'Bakım penceresi dışında';

  @override
  String get fleetPhpStateDownloading => 'İndiriliyor';

  @override
  String get fleetPhpStateRestarting => 'Kuruluyor';

  @override
  String get fleetPhpStateConfirming => 'Sağlık kontrolü';

  @override
  String get fleetPhpStateApplied => 'Kuruldu';

  @override
  String get fleetPhpStateFailed => 'Başarısız';

  @override
  String get fleetPhpStateRolledBack => 'Geri döndü';

  @override
  String get fleetPhpStateUninstalled => 'Kaldırıldı';

  @override
  String fleetJavaStatusOffer(String version) {
    return '$version kuruluyor';
  }

  @override
  String get fleetJavaStatusUpToDate => 'Güncel';

  @override
  String get fleetJavaStatusModeOff => 'Kapalı';

  @override
  String get fleetJavaStatusManual => 'Elle';

  @override
  String get fleetJavaStatusNotReported => 'Raporlanmıyor';

  @override
  String get fleetJavaStatusNotCapable => 'Kurulamaz';

  @override
  String get fleetJavaStatusInvalidVersion => 'Bilinmeyen agent sürümü';

  @override
  String get fleetJavaStatusNoCatalog => 'Sürüm kataloğu yok';

  @override
  String get fleetJavaStatusTargetUnavailable => 'Sürüm bulunamadı';

  @override
  String get fleetJavaStatusNoArtifact => 'Sürümde jar yok';

  @override
  String get fleetJavaStatusAlreadyFailed => 'Geri döndü';

  @override
  String get fleetJavaStatusNotInWave => 'Sonraki dalgada';

  @override
  String get fleetJavaStatusOutsideWindow => 'Bakım penceresi dışında';

  @override
  String get fleetJavaStateInstalled => 'Kurulu';

  @override
  String get fleetJavaStateStaged => 'Kuruluyor';

  @override
  String get fleetJavaStateRestartPending => 'Yeniden başlatma bekliyor';

  @override
  String get fleetJavaStateUnmanaged => 'Yönetilmiyor';

  @override
  String get fleetJavaStateError => 'Hata';

  @override
  String get fleetJavaStateNotFound => 'Kurulu değil';

  @override
  String get fleetStatusOffer => 'Güncelleme sunuldu';

  @override
  String get fleetStatusNoCatalog => 'Sürüm kataloğu yok';

  @override
  String get fleetStatusModeOff => 'Güncellemeler kapalı';

  @override
  String get fleetStatusNotifyOnly => 'Yalnızca bildirim';

  @override
  String get fleetStatusInvalidVersion => 'Bilinmeyen sürüm';

  @override
  String get fleetStatusHold => 'Beklemede';

  @override
  String get fleetStatusNotCapable => 'Kendini güncelleyemez';

  @override
  String get fleetStatusNoRollout => 'Rollout yok';

  @override
  String get fleetStatusRolloutPaused => 'Rollout duraklatıldı';

  @override
  String get fleetStatusRolloutHalted => 'Rollout durduruldu';

  @override
  String get fleetStatusRolloutOutdated => 'Yeni rollout bekleniyor';

  @override
  String get fleetStatusNotInRollout => 'Rollout\'ta değil';

  @override
  String get fleetStatusUpToDate => 'Güncel';

  @override
  String get fleetStatusNotInWave => 'Sonraki dalgada';

  @override
  String get fleetStatusTargetUnavailable => 'Hedef sürüm yok';

  @override
  String get fleetStatusIncompatible => 'Yükseltme yolu yok';

  @override
  String get fleetStatusAlreadyFailed => 'Güncelleme başarısız';

  @override
  String get fleetStatusNoArtifact => 'Platform için derleme yok';

  @override
  String get fleetStatusOutsideWindow => 'Bakım penceresi dışında';

  @override
  String get fleetInstallMethodsTarball => 'Tarball';

  @override
  String get fleetInstallMethodsDeb => 'deb paketi';

  @override
  String get fleetInstallMethodsRpm => 'rpm paketi';

  @override
  String get fleetInstallMethodsContainer => 'Container';

  @override
  String get fleetInstallMethodsDev => 'Geliştirme derlemesi';

  @override
  String get fleetInstallMethodsZip => 'Zip arşivi (install.ps1)';

  @override
  String get fleetInstallMethodsMsi => 'MSI paketi';

  @override
  String get fleetInstallMethodsUnknown => 'Bilinmiyor';

  @override
  String fleetJavaRestartHint(String version) {
    return 'Java agent $version sürümünü yüklemek için bu uygulamaları yeniden başlatın. Infra agent onları asla yeniden başlatmaz; o zamana kadar başladıkları sürümle çalışırlar.';
  }

  @override
  String get fleetJavaContainer => 'Container';

  @override
  String get fleetJavaNotManaged => 'Yönetilmiyor';

  @override
  String get fleetJavaRestart => 'Yeniden başlatma bekliyor';

  @override
  String get fleetJavaCurrent => 'Güncel';

  @override
  String get fleetJavaUnknown => 'Bilinmiyor';

  @override
  String fleetSummaryActive(String active, String total) {
    return '$total agent\'tan $active tanesi aktif';
  }

  @override
  String fleetSummaryCapable(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count agent kendini güncelleyebilir',
      one: '$count agent kendini güncelleyebilir',
    );
    return '$_temp0';
  }

  @override
  String get fleetSummaryNotCapable => 'Kendini güncelleyemeyenler';

  @override
  String get fleetSummaryVersions => 'Sürümler';

  @override
  String fleetSummaryHostsCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count agent',
      one: '$count agent',
    );
    return '$_temp0';
  }

  @override
  String get fleetSummaryLatest => 'en yeni';

  @override
  String get fleetSummaryOutdated => 'eski';

  @override
  String get fleetSummaryUnsupportedCount => 'Desteklenmeyen';

  @override
  String get fleetSummaryHeld => 'Beklemede';

  @override
  String get fleetSummaryPinned => 'Sabitlenmiş';

  @override
  String get fleetSummaryReleases => 'Sürümler (release)';

  @override
  String get fleetSummaryStable => 'Kararlı';

  @override
  String get fleetSummaryBeta => 'Beta';

  @override
  String get fleetSummaryNone => 'Sürüm yok';

  @override
  String get fleetSummaryTarget => 'Politika hedefi';

  @override
  String get fleetSummaryTargetPatch => 'Her minor sürümün en yeni yaması';

  @override
  String get fleetSummaryNotes => 'Notlar';

  @override
  String get fleetSummaryCatalog => 'Sürüm kataloğu';

  @override
  String get fleetSummaryCatalogStatusOk => 'Doğrulandı';

  @override
  String get fleetSummaryCatalogStatusPending => 'Yükleniyor';

  @override
  String get fleetSummaryCatalogStatusError => 'Hata';

  @override
  String get fleetSummaryCatalogStatusDisabled => 'Kapalı';

  @override
  String fleetSummaryOldestSupported(String version) {
    return 'Desteklenen en eski agent: $version';
  }

  @override
  String fleetSummaryUpdateAvailable(String count, String version) {
    return 'Güncelleme var: $count agent $version sürümünün gerisinde.';
  }

  @override
  String get fleetSummaryUpdateAvailableNotify =>
      'Politika yalnızca bildiriyor; göndermek için Otomatik\'i seçin.';

  @override
  String get navIntegrations => 'Entegrasyonlar';

  @override
  String get integrationsEmpty => 'Agent\'lar bir entegrasyon keşfetmedi.';

  @override
  String get integrationsSearch => 'Entegrasyon ara';

  @override
  String get integEnabled => 'topluyor';

  @override
  String get integNeedsConfig => 'yapılandırma gerek';

  @override
  String get integError => 'hata';

  @override
  String get integNotAvailable => 'kullanılamıyor';

  @override
  String integCounts(int enabled, int needs, int error) {
    return '$enabled topluyor, $needs yapılandırma bekliyor, $error hatalı';
  }

  @override
  String get navProfiles => 'Profilleme';

  @override
  String get profilesEmpty => 'Bu aralıkta profillenen bir şey yok.';

  @override
  String get profilesSearch => 'Servis ve tür ara';

  @override
  String profileSamples(int count) {
    return '$count örnek';
  }

  @override
  String get profileFunctions => 'Kendi süresine göre';

  @override
  String get profileNoFunctions =>
      'Bu profilin yükünü taşıyan bir fonksiyon yok.';

  @override
  String profileShare(String percent) {
    return '%$percent';
  }

  @override
  String get profileOfShown =>
      'Oranlar gösterilen satırlara göre, tüm aralığa göre değil.';

  @override
  String get navAddData => 'Veri ekle';

  @override
  String get addDataOtlpHttp => 'HTTP üzerinden OTLP';

  @override
  String get addDataOtlpGrpc => 'gRPC üzerinden OTLP';

  @override
  String get addDataCopied => 'Kopyalandı';

  @override
  String get addDataVersions => 'Sürümler';

  @override
  String addDataServer(String version) {
    return 'Sunucu $version';
  }

  @override
  String addDataAgent(String version, String channel) {
    return 'Agent\'lar $version sürümüne sabitli ($channel)';
  }

  @override
  String get addDataAgentDev =>
      'Geliştirme derlemesi; komutlar bir sürüme sabitlemiyor.';

  @override
  String get addDataBrowser => 'Tarayıcı verisi';

  @override
  String addDataCorsOn(String origins) {
    return 'İzin verilenler: $origins';
  }

  @override
  String get addDataCorsOff =>
      'Yapılandırılmamış, yani tarayıcı bu sunucuya gönderemez.';

  @override
  String get addDataSourcesOnWeb =>
      'Veri kaynakları ve kurulum komutları webde; bu ekranda bir şeyi bu sunucuya yöneltmek için gerekenler var.';

  @override
  String get addDataEndpointDerived =>
      'Yapılandırılmamış, türetilmiş — dışarıdan erişilebildiğini doğrulayın.';

  @override
  String get onboardingForbidden => 'Rolünüz bunu görmeye izin vermiyor.';

  @override
  String get hostRuns => 'Burada koşanlar';

  @override
  String get hostNoServices =>
      'Agent bu sunucu için henüz bir snapshot bildirmedi.';

  @override
  String hostServicesFailed(String detail) {
    return 'Burada ne koştuğu okunamadı: $detail';
  }

  @override
  String get hostNothingFound => 'Agent tanıdığı bir şey bulamadı.';

  @override
  String get hostCpu => 'İşlemci';

  @override
  String get hostMemory => 'Bellek';

  @override
  String get hostDisk => 'Disk';

  @override
  String get hostLoad => 'Yük';

  @override
  String hostAgent(String version) {
    return 'Agent $version';
  }

  @override
  String get hostAttributes => 'Kaynak öznitelikleri';

  @override
  String get containerCpu => 'İşlemci';

  @override
  String get containerMemory => 'Bellek';

  @override
  String get containerNetwork => 'Ağ';

  @override
  String get containerDisk => 'Blok G/Ç';

  @override
  String get containerNoSeries => 'Bu aralıkta örnek alınmamış.';

  @override
  String containerSeriesFailed(String detail) {
    return 'Grafikler okunamadı: $detail';
  }

  @override
  String get containerNoLimit =>
      'Bellek sınırı yok, gösterilecek bir oran da yok.';

  @override
  String containerRestarts(int count) {
    return '$count yeniden başlatma';
  }

  @override
  String get containerImage => 'İmaj';

  @override
  String get containerAttributes => 'Öznitelikler';

  @override
  String containerOn(String host) {
    return '$host üzerinde';
  }

  @override
  String get containerRxTx => 'gelen / giden';

  @override
  String get containerReadWrite => 'okuma / yazma';

  @override
  String get podContainers => 'Container\'lar';

  @override
  String get podEvents => 'Olaylar';

  @override
  String get podNoEvents => 'Bu pod hakkında olay yok.';

  @override
  String podEventsFailed(String detail) {
    return 'Olaylar okunamadı: $detail';
  }

  @override
  String get podLabels => 'Etiketler';

  @override
  String get podServices => 'Servisler';

  @override
  String get podRestartsLabel => 'Yeniden başlatma';

  @override
  String get podNode => 'Düğüm';

  @override
  String get podReady => 'hazır';

  @override
  String get podNotReady => 'hazır değil';

  @override
  String podEventCount(int count) {
    return '$count×';
  }

  @override
  String get podCpu => 'İşlemci';

  @override
  String get podMemory => 'Çalışma kümesi';

  @override
  String get anomaliesTab => 'Ani değişimler';

  @override
  String get anomaliesAbout =>
      'openlog her servis, web sitesi, sunucu ve log için neyin normal olduğunu öğrenir, birden değişeni bildirir. Kural yazmak gerekmez.';

  @override
  String get anomaliesActive => 'Şu an';

  @override
  String get anomaliesEnded => 'Biten';

  @override
  String get anomaliesAll => 'Hepsi';

  @override
  String get anomaliesAllAreas => 'Bütün alanlar';

  @override
  String get anomaliesArea => 'Alan';

  @override
  String get anomaliesAreaService => 'Servisler';

  @override
  String get anomaliesAreaWeb => 'Web siteleri';

  @override
  String get anomaliesAreaHost => 'Sunucular';

  @override
  String get anomaliesAreaLog => 'Loglar';

  @override
  String get anomaliesSubjectService => 'servis';

  @override
  String get anomaliesSubjectSite => 'web sitesi';

  @override
  String get anomaliesSubjectHost => 'sunucu';

  @override
  String get anomaliesSubjectProgram => 'program';

  @override
  String get anomaliesSignalResponseTime => 'cevap süresi';

  @override
  String get anomaliesSignalRequests => 'istek sayısı';

  @override
  String get anomaliesSignalErrorRate => 'hata oranı';

  @override
  String get anomaliesSignalVisitors => 'ziyaretçi sayısı';

  @override
  String get anomaliesSignalPageViews => 'sayfa görüntüleme';

  @override
  String get anomaliesSignalPageLoad => 'sayfa açılış süresi';

  @override
  String get anomaliesSignalBrowserErrors => 'tarayıcı hataları';

  @override
  String get anomaliesSignalCpu => 'CPU';

  @override
  String get anomaliesSignalMemory => 'bellek';

  @override
  String get anomaliesSignalDisk => 'disk kullanımı';

  @override
  String get anomaliesSignalNetworkIn => 'gelen trafik';

  @override
  String get anomaliesSignalNetworkOut => 'giden trafik';

  @override
  String get anomaliesSignalLogLines => 'log satırı';

  @override
  String get anomaliesSignalLogErrors => 'logdaki hatalar';

  @override
  String anomaliesUp(String subject, String signal) {
    return '$subject: $signal arttı';
  }

  @override
  String anomaliesDown(String subject, String signal) {
    return '$subject: $signal düştü';
  }

  @override
  String anomaliesPerMinute(String value) {
    return 'dakikada $value';
  }

  @override
  String anomaliesNormalHigh(String value) {
    return 'normalde en çok $value';
  }

  @override
  String anomaliesNormalLow(String value) {
    return 'normalde en az $value';
  }

  @override
  String get anomaliesEmpty => 'Birden değişen bir şey yok.';

  @override
  String get anomaliesEmptyAll => 'Henüz ani bir değişim bulunmadı.';

  @override
  String anomaliesOthers(int count) {
    return 'aynı sırada $count değişim daha';
  }

  @override
  String anomaliesWatched(int count) {
    return '$count servis, site, sunucu ve log izleniyor.';
  }

  @override
  String anomaliesLearning(int count, String until) {
    return '$count tanesi hâlâ öğreniliyor, bitişi $until.';
  }

  @override
  String anomaliesSkipped(int count) {
    return '$count tanesi sayı sınırını aştığı için dışarıda kaldı.';
  }

  @override
  String get anomaliesOff => 'Ani değişimler aranmıyor.';

  @override
  String get anomaliesStarting =>
      'openlog neyin normal olduğunu öğrenmek için son dört haftayı okuyor. Birkaç dakika sürer.';

  @override
  String get anomaliesBehind =>
      'Arama yetişemiyor ya da hata veriyor; burada eksik olabilir. Nedeni openlog-alert\'in logunda yazar.';

  @override
  String get anomaliesOver => 'Bitti';

  @override
  String get anomaliesRecovered => 'normale döndü';

  @override
  String get anomaliesNewLevel => 'yeni düzey artık normal';

  @override
  String get anomaliesMarked => 'normal denildi';

  @override
  String get anomaliesNoData => 'artık veri yok';

  @override
  String get anomaliesSwitchedOff => 'kapatıldı';

  @override
  String anomaliesCurve(String signal) {
    return '$signal ve normal aralığı';
  }

  @override
  String get anomaliesValue => 'Değer';

  @override
  String get anomaliesNormalRange => 'Normal aralık';

  @override
  String get anomaliesDeployed => 'deployment';

  @override
  String get anomaliesNoCurve => 'O zamanın değerleri artık saklanmıyor.';

  @override
  String anomaliesTimesMore(String ratio) {
    return 'Her zamankinin $ratio katı';
  }

  @override
  String anomaliesShare(String percent) {
    return 'Her zamankinin $percent kadarı';
  }

  @override
  String anomaliesBegan(String when) {
    return 'Başladı: $when';
  }

  @override
  String anomaliesEndedAt(String when) {
    return 'Bitti: $when';
  }

  @override
  String anomaliesDeployment(String service, String version, String previous) {
    return 'Hemen öncesinde $service deploy edildi: $version, önceki $previous';
  }

  @override
  String get anomaliesTogether => 'Aynı sırada başlayanlar';

  @override
  String get anomaliesTogetherHint =>
      'İlk başlayan en üstte; sorun büyük ihtimalle oradan başladı.';

  @override
  String get anomaliesWhy => 'Neden bildirildi';

  @override
  String get anomaliesOpenIncident => 'Olayı aç';

  @override
  String get anomaliesOpenService => 'Servisi aç';

  @override
  String get anomaliesOpenSite => 'Web sitesini aç';

  @override
  String get anomaliesOpenHost => 'Sunucuyu aç';

  @override
  String get anomaliesOpenLogs => 'Logları aç';

  @override
  String get anomaliesWhyWeekly =>
      'Son dört haftanın aynı günü ve aynı saatiyle karşılaştırıldı.';

  @override
  String get anomaliesWhyDaily => 'Son günlerin aynı saatiyle karşılaştırıldı.';

  @override
  String get anomaliesWhyRecent =>
      'Henüz az şey biliniyor; son saatler ve günlerle karşılaştırıldı ve daha büyük bir fark arandı.';

  @override
  String get anomaliesWhySudden =>
      'Değer dakikalar içinde değişti ve aralığın dışında kaldı.';

  @override
  String get anomaliesWhyStopped =>
      'Hiçbir şey gelmiyor, oysa başka veri geliyor.';

  @override
  String get anomaliesWhyFirst =>
      'Diğerlerinden önce başladı; sorun büyük ihtimalle buradan başladı.';

  @override
  String get anomaliesWhyDeployment => 'Hemen öncesinde bir deployment vardı.';

  @override
  String get anomaliesWhyBusy => 'Kritik, çünkü çok kullanılıyor.';

  @override
  String get anomaliesExpectedTitle => 'Bu normal mi?';

  @override
  String get anomaliesExpectedOnce => 'Evet, bu seferlik';

  @override
  String get anomaliesExpectedHint =>
      'Burada biter. Bir hafta içinde aynısı olursa, daha büyük olmadıkça bildirilmez.';

  @override
  String anomaliesExpectedSignal(String signal, String subject) {
    return '$subject için bunu hiç bildirme: $signal';
  }

  @override
  String anomaliesExpectedSubject(String subject) {
    return '$subject için hiçbir şey bildirme';
  }

  @override
  String get anomaliesExpectedDone => 'Normal olarak işaretlendi.';

  @override
  String get anomaliesExpectedReadOnly =>
      'Üyeler bir değişime normal diyebilir.';

  @override
  String get anomaliesSettings => 'Ani değişim ayarları';

  @override
  String get anomaliesEnabled => 'Ani değişimleri ara';

  @override
  String get anomaliesWhere => 'Nerede';

  @override
  String get anomaliesNotify => 'Ne bildirilsin';

  @override
  String get anomaliesNotifyAll => 'Her değişim';

  @override
  String get anomaliesNotifyBig =>
      'Yalnız büyükler: kritik olan ya da üç katına çıkan';

  @override
  String get anomaliesNotifyNone => 'Hiçbiri: yalnız burada listelenir';

  @override
  String get anomaliesNotifyHint =>
      'Bildirilen değişim bir olay açar ve kanallarınıza gider; yönlendirme kuralınız varsa ona göre.';

  @override
  String get anomaliesSensitivity => 'Ne kadar hassas';

  @override
  String get anomaliesSensitivityLow => 'Az: yalnız belirgin değişimler';

  @override
  String get anomaliesSensitivityNormal => 'Normal';

  @override
  String get anomaliesSensitivityHigh => 'Çok: küçük değişimler de';

  @override
  String get anomaliesMuted => 'Bildirilmeyenler';

  @override
  String get anomaliesMutedEmpty =>
      'Her şey bildiriliyor. Kalıcı olarak normal dedikleriniz burada görünür.';

  @override
  String get anomaliesMutedAll => 'her şeyi';

  @override
  String get anomaliesUnmute => 'Yeniden bildir';

  @override
  String get anomaliesSave => 'Kaydet';

  @override
  String get anomaliesSettingsReadOnly =>
      'Bu ayarları yöneticiler değiştirebilir.';

  @override
  String get navRules => 'Kurallar';

  @override
  String get rulesEmpty => 'Alarm kuralı yok.';

  @override
  String get rulesSearch => 'Kural ara';

  @override
  String get ruleFiring => 'tetikte';

  @override
  String get rulePending => 'bekliyor';

  @override
  String get ruleOk => 'normal';

  @override
  String get ruleError => 'hata';

  @override
  String get ruleDisabled => 'kapalı';

  @override
  String ruleOpenIncidents(int count) {
    return '$count açık';
  }

  @override
  String ruleEvery(int seconds) {
    return '$seconds sn\'de bir';
  }

  @override
  String get ruleDisableTitle => 'Bu kural kapatılsın mı?';

  @override
  String ruleDisableBody(int count) {
    return 'Değerlendirmeyi bırakacak, ve $count açık olayı da çözülecek. Şu an haber verdiği ne varsa takip edilmeyi bırakır.';
  }

  @override
  String get ruleDisableBodyNone =>
      'Biri yeniden açana kadar değerlendirmeyi bırakacak.';

  @override
  String get ruleDisableConfirm => 'Kapat';

  @override
  String get ruleEnableTitle => 'Bu kural yeniden açılsın mı?';

  @override
  String get ruleEnableConfirm => 'Aç';

  @override
  String get ruleCancel => 'Vazgeç';

  @override
  String ruleCheckAnomalySamples(int count) {
    return 'Bu geçmiş yalnızca $count temel çizgi örneği veriyor.';
  }

  @override
  String get ruleCheckAnomalySeason =>
      'Pencere mevsimi (bir saat, bir gün ya da bir hafta) tam bölmeli.';

  @override
  String get ruleCheckFilterValues => 'En az bir değer girin.';

  @override
  String get ruleCheckLabelKey =>
      'Harf, rakam, nokta, tire ve alt çizgi kullanın.';

  @override
  String get ruleCheckNumber => 'Bir sayı girin.';

  @override
  String get ruleCheckOqlQuery =>
      'Bu sorgu bir alarm kuralında kullanılamaz (aşağıya bakın).';

  @override
  String ruleCheckRange(String min, String max) {
    return '$min ile $max arasında olmalı.';
  }

  @override
  String get ruleCheckRecoverySide => 'Eşiğin alarm tarafında olamaz.';

  @override
  String get ruleCheckRenotify =>
      '0 (hiçbir zaman) ya da 5 dakika ile 7 gün arasında.';

  @override
  String get ruleCheckRequired => 'Zorunlu.';

  @override
  String get ruleCheckUrl => 'http(s) URL\'si girin.';

  @override
  String ruleDeleteBody(String name) {
    return '“$name” bir daha değerlendirilmez ve açık olayları çözülür.';
  }

  @override
  String get ruleDeleteTitle => 'Kural silinsin mi?';

  @override
  String get ruleFormAddChannel => 'Kanal ekle';

  @override
  String get ruleFormAddFilter => 'Filtre ekle';

  @override
  String get ruleFormAddLabel => 'Etiket ekle';

  @override
  String get ruleFormAggregation => 'Toplama';

  @override
  String get ruleFormAggregationsAvg => 'ortalama';

  @override
  String get ruleFormAggregationsCount => 'sayı';

  @override
  String get ruleFormAggregationsLast => 'son değer';

  @override
  String get ruleFormAggregationsMax => 'en yüksek';

  @override
  String get ruleFormAggregationsMin => 'en düşük';

  @override
  String get ruleFormAggregationsP50 => 'p50';

  @override
  String get ruleFormAggregationsP95 => 'p95';

  @override
  String get ruleFormAggregationsP99 => 'p99';

  @override
  String get ruleFormAggregationsRate => 'saniyelik oran';

  @override
  String get ruleFormAggregationsSum => 'toplam';

  @override
  String get ruleFormAnomalyHint =>
      'Temel çizgi, geçmiş boyunca aynı mevsimsel dilimin medyanıdır. Değer, sapmanın banda oranıdır: kural 1\'de, yani normalden tam duyarlılık kadar standart sapma uzakta alarm verir.';

  @override
  String get ruleFormAnomalyPreviewHint =>
      'Grafik ham sinyali değil sapmayı gösterir: 1\'deki çizgi temel çizgi bandının sınırıdır.';

  @override
  String get ruleFormAnomalySignalsApm => 'APM servisi';

  @override
  String get ruleFormAnomalySignalsMetric => 'metrik';

  @override
  String get ruleFormAnySeverity => 'hepsi';

  @override
  String get ruleFormApmMetric => 'APM metriği';

  @override
  String get ruleFormApmMetricsApdex => 'Apdex';

  @override
  String get ruleFormApmMetricsAvgMs => 'ortalama gecikme (ms)';

  @override
  String get ruleFormApmMetricsErrorRate => 'hata oranı';

  @override
  String get ruleFormApmMetricsErrors => 'hatalar';

  @override
  String get ruleFormApmMetricsP50Ms => 'p50 gecikme (ms)';

  @override
  String get ruleFormApmMetricsP95Ms => 'p95 gecikme (ms)';

  @override
  String get ruleFormApmMetricsP99Ms => 'p99 gecikme (ms)';

  @override
  String get ruleFormApmMetricsThroughput => 'verim (istek/dk)';

  @override
  String get ruleFormAuto => 'otomatik';

  @override
  String get ruleFormChangeCategory => 'İzlenecek öğe';

  @override
  String get ruleFormChangeHint =>
      'İki envanter snapshot\'ının karşılaştırmasında bulunan her değişiklik için bir kez tetiklenir ve pencereden çıkınca kapanır. Agent saatte bir ve portlar, paketler ya da birimler değişince snapshot alır.';

  @override
  String get ruleFormChangeKinds => 'Değişiklik türleri';

  @override
  String get ruleFormChannelDisabled => 'kapalı';

  @override
  String get ruleFormChannels => 'Bildirim kanalları';

  @override
  String get ruleFormCreate => 'Kural oluştur';

  @override
  String get ruleFormDescription => 'Açıklama';

  @override
  String get ruleFormDimensions => 'Öznitelik boyutları';

  @override
  String get ruleFormDimensionsHint =>
      'Virgülle ayırın, örn. attr.cpu.mode, resource.env';

  @override
  String get ruleFormDirection => 'Sinyal şu olduğunda alarm ver';

  @override
  String get ruleFormDirectionsBoth => 'bandın dışında';

  @override
  String get ruleFormDirectionsLower => 'bandın altında';

  @override
  String get ruleFormDirectionsUpper => 'bandın üstünde';

  @override
  String get ruleFormEditTitle => 'Alarm kuralını düzenle';

  @override
  String get ruleFormEnabled => 'Açık';

  @override
  String get ruleFormEnvironment => 'Ortam';

  @override
  String get ruleFormEnvironmentHint => 'Boş = tüm ortamlar';

  @override
  String get ruleFormErrorEventHint =>
      'Olay algılanınca hata grubu başına bir olay açılır; \"en az şu süre\" uygulanmaz.';

  @override
  String get ruleFormErrorMatch => 'Hata türü veya mesajı şunu içeriyor';

  @override
  String get ruleFormEvent => 'Olay';

  @override
  String get ruleFormEventHint =>
      'Olay kuralları değişiklik algılanınca olay açar; \"en az şu süre\" uygulanmaz.';

  @override
  String get ruleFormEventsNewGroup => 'yeni bir hata grubu ortaya çıktı';

  @override
  String get ruleFormEventsPortOpened => 'yeni bir dinleme portu açıldı';

  @override
  String get ruleFormEventsRegressed => 'çözülmüş bir hata grubu geri döndü';

  @override
  String get ruleFormEventsServiceDisappeared =>
      'keşfedilen bir servis kayboldu';

  @override
  String get ruleFormFieldsAttr => 'öznitelik';

  @override
  String get ruleFormFieldsHostId => 'sunucu kimliği';

  @override
  String get ruleFormFieldsHostName => 'sunucu adı';

  @override
  String get ruleFormFieldsResource => 'kaynak özniteliği';

  @override
  String get ruleFormFieldsServiceName => 'servis adı';

  @override
  String get ruleFormFilterField => 'Alan';

  @override
  String get ruleFormFilterKey => 'Öznitelik anahtarı';

  @override
  String get ruleFormFilterOp => 'Operatör';

  @override
  String get ruleFormFilterValues => 'Değerler';

  @override
  String get ruleFormFilterValuesHint =>
      'içinde / içinde değil için virgülle ayırın';

  @override
  String get ruleFormFilters => 'Filtreler';

  @override
  String get ruleFormFixErrors => 'İşaretli alanları düzeltin.';

  @override
  String get ruleFormFlapping => 'Kararsız sinyal koruması';

  @override
  String get ruleFormFlappingHint =>
      'Bu kadar sık alarm veren bir sinyalin olayı, bekleme süresi boyunca sakin kalana kadar açık kalır';

  @override
  String get ruleFormFlappingHold => 'İyileşmeyi bekle';

  @override
  String get ruleFormFlappingTransitions => 'Açılış sayısı';

  @override
  String get ruleFormFlappingWindow => 'Süre içinde';

  @override
  String get ruleFormFor => 'En az şu süre boyunca';

  @override
  String get ruleFormForHint =>
      'Olay açılmadan önce koşulun bu süre boyunca sağlanması gerekir';

  @override
  String get ruleFormGroupBy => 'Her biri için ayrı seri';

  @override
  String get ruleFormGroupEnvironment => 'ortam';

  @override
  String get ruleFormGroupHost => 'sunucu';

  @override
  String get ruleFormGroupNamespace => 'ad alanı';

  @override
  String get ruleFormGroupService => 'servis';

  @override
  String get ruleFormGroupTransaction => 'transaction';

  @override
  String get ruleFormInterval => 'Değerlendirme aralığı';

  @override
  String get ruleFormKeyPattern => 'Öğe anahtarı';

  @override
  String get ruleFormKeyPatternHint =>
      'Anahtarda geçen metin, örneğin ssh. Herhangi bir metin yerine * yazılırsa anahtarın tamamı eşleşmelidir. Boş: tüm öğeler.';

  @override
  String ruleFormLabelKey(String n) {
    return '$n. etiket anahtarı';
  }

  @override
  String ruleFormLabelValue(String n) {
    return '$n. etiket değeri';
  }

  @override
  String get ruleFormLabels => 'Etiketler';

  @override
  String get ruleFormLookback => 'Beklenen süre';

  @override
  String get ruleFormLookbackDays => 'Temel çizgi geçmişi (gün)';

  @override
  String get ruleFormMatch => 'Öğe anahtarı şunu içeriyor';

  @override
  String get ruleFormMetric => 'Metrik';

  @override
  String get ruleFormMetricPick =>
      'Bir ad yazın ya da son 24 saatte raporlanan metriklerden seçin';

  @override
  String get ruleFormMinCount => 'Pencerede en az oluşum';

  @override
  String get ruleFormMinDeviation => 'En az sapma';

  @override
  String get ruleFormMinDeviationHint =>
      'Bu mutlak değişimin altında alarm verilmez (0 = kapalı)';

  @override
  String get ruleFormMinRequests => 'Penceredeki en az istek sayısı';

  @override
  String get ruleFormMinSamples => 'En az temel çizgi örneği';

  @override
  String get ruleFormMissingBreach => 'eşiği aşmış say';

  @override
  String get ruleFormMissingData => 'Veri eksik olduğunda';

  @override
  String get ruleFormMissingKeep => 'mevcut durumu koru';

  @override
  String get ruleFormMissingOk => 'iyileşmiş say';

  @override
  String get ruleFormName => 'Ad';

  @override
  String get ruleFormNewTitle => 'Yeni alarm kuralı';

  @override
  String get ruleFormNoChannels =>
      'Henüz kanal yok. Yöneticiler Kanallar bölümünde oluşturur.';

  @override
  String get ruleFormNoChannelsYet =>
      'Henüz kanal yok. Buradan ekleyin; kural olduğu gibi kalır.';

  @override
  String get ruleFormOperator => 'Değer şu olduğunda alarm ver';

  @override
  String get ruleFormOperatorsGt => 'eşiğin üstünde';

  @override
  String get ruleFormOperatorsGte => 'eşikte ya da üstünde';

  @override
  String get ruleFormOperatorsLt => 'eşiğin altında';

  @override
  String get ruleFormOperatorsLte => 'eşikte ya da altında';

  @override
  String get ruleFormOpsContains => 'içerir';

  @override
  String get ruleFormOpsEq => 'eşittir';

  @override
  String get ruleFormOpsIn => 'içinde';

  @override
  String get ruleFormOpsNeq => 'eşit değildir';

  @override
  String get ruleFormOpsNotIn => 'içinde değil';

  @override
  String get ruleFormOqlQuery => 'OQL sorgusu';

  @override
  String get ruleFormOqlQueryHint =>
      'Tam olarak bir sütun; FACET öznitelikleri serilere dönüşür. SINCE/UNTIL yerine pencere kullanılır.';

  @override
  String get ruleFormQuery => 'Log metni şunu içeriyor';

  @override
  String get ruleFormRecoveryFor => 'En az şu süre iyileşmiş';

  @override
  String get ruleFormRecoveryHint => 'Boş = eşikle aynı (histerezis yok)';

  @override
  String get ruleFormRecoveryThreshold => 'İyileşme eşiği';

  @override
  String ruleFormRemoveFilter(String n) {
    return '$n. filtreyi kaldır';
  }

  @override
  String ruleFormRemoveLabel(String n) {
    return '$n. etiketi kaldır';
  }

  @override
  String get ruleFormRenotify => 'Yeniden bildirim aralığı';

  @override
  String get ruleFormRenotifyHint => '0 = hiçbir zaman; üstlenilince durur';

  @override
  String get ruleFormRunbook => 'Runbook URL\'si';

  @override
  String get ruleFormSave => 'Kuralı kaydet';

  @override
  String get ruleFormSaved => 'Kural kaydedildi';

  @override
  String get ruleFormSeasonalitiesDaily => 'günlük';

  @override
  String get ruleFormSeasonalitiesHourly => 'saatlik';

  @override
  String get ruleFormSeasonalitiesNone => 'yok (yakın geçmiş)';

  @override
  String get ruleFormSeasonalitiesWeekly => 'haftalık';

  @override
  String get ruleFormSeasonality => 'Mevsimsellik';

  @override
  String get ruleFormSectionsCondition => 'Koşul';

  @override
  String get ruleFormSectionsEvaluation => 'Değerlendirme';

  @override
  String get ruleFormSectionsNotifications => 'Bildirimler';

  @override
  String get ruleFormSensitivity => 'Duyarlılık (σ)';

  @override
  String get ruleFormSensitivityHint =>
      'Bandın yarı genişliği, standart sapma cinsinden; 3 iyi bir başlangıçtır';

  @override
  String get ruleFormSeriesAggregation => 'Seriler arasında';

  @override
  String get ruleFormSeriesAggregationsAvg => 'ortalama';

  @override
  String get ruleFormSeriesAggregationsMax => 'en yüksek';

  @override
  String get ruleFormSeriesAggregationsMin => 'en düşük';

  @override
  String get ruleFormSeriesAggregationsSum => 'toplam';

  @override
  String get ruleFormServiceName => 'Servis';

  @override
  String get ruleFormServiceNameAllHint => 'Boş = tüm servisler';

  @override
  String get ruleFormSeverity => 'Önem derecesi';

  @override
  String get ruleFormSeverityMin => 'En düşük önem derecesi';

  @override
  String get ruleFormSignal => 'Sinyal';

  @override
  String get ruleFormSignalsHost => 'sunucu (herhangi bir telemetri)';

  @override
  String get ruleFormSignalsLog => 'loglar';

  @override
  String get ruleFormSignalsMetric => 'metrik';

  @override
  String get ruleFormThreshold => 'Eşik';

  @override
  String get ruleFormTransactionHint => 'Boş = tüm transaction\'lar';

  @override
  String get ruleFormTransactionName => 'Transaction';

  @override
  String get ruleFormType => 'Kural türü';

  @override
  String get ruleFormUnexplainedOnly =>
      'Paket kurulumu, yükseltmesi ya da kaldırılmasının açıkladığı değişiklikleri dışarıda bırak';

  @override
  String get ruleFormUnitsD => 'gün';

  @override
  String get ruleFormUnitsH => 'saat';

  @override
  String get ruleFormUnitsM => 'dakika';

  @override
  String get ruleFormUnitsS => 'saniye';

  @override
  String get ruleFormUseQuery => 'Bu sorguyu kullan';

  @override
  String get ruleFormWindow => 'Pencere';

  @override
  String get ruleOqlColumns => 'Sorgu tam olarak bir sütun döndürmelidir.';

  @override
  String get ruleOqlCompare => 'COMPARE WITH alarm kurallarında desteklenmez.';

  @override
  String get ruleOqlHistogram => 'histogram() alarm kurallarında desteklenmez.';

  @override
  String get ruleOqlSince => 'SINCE\'i kaldırın: aralığı pencere belirler.';

  @override
  String get ruleOqlTimeseries =>
      'TIMESERIES\'i kaldırın: kural kendi penceresini değerlendirir.';

  @override
  String get ruleOqlUntil => 'UNTIL\'i kaldırın: aralığı pencere belirler.';

  @override
  String get ruleOqlVariables =>
      'Pano değişkenleri alarm kurallarında desteklenmez.';

  @override
  String get rulePreviewApproximate =>
      'Değerler yaklaşıktır: önizleme adımı değerlendirmeden daha kaba.';

  @override
  String get rulePreviewChartTitle =>
      'Eşik ve alarm verilecek dönemlerle kural koşulunun önizlemesi';

  @override
  String rulePreviewHoursOption(int count) {
    return 'son $count saat';
  }

  @override
  String get rulePreviewInvalid => 'Önizlemeyi görmek için koşulu tamamlayın.';

  @override
  String get rulePreviewLoading => 'Kural değerlendiriliyor…';

  @override
  String rulePreviewMoreSeries(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '+$count seri daha gösterilmiyor',
      one: '+$count seri daha gösterilmiyor',
    );
    return '$_temp0';
  }

  @override
  String get rulePreviewNoSeries => 'Bu aralıkta koşula uyan veri yok.';

  @override
  String rulePreviewRecoveryLine(String value) {
    return 'iyileşme $value';
  }

  @override
  String get rulePreviewSeries => 'değer';

  @override
  String rulePreviewThresholdLine(String value) {
    return 'eşik $value';
  }

  @override
  String get rulePreviewTitle => 'Önizleme';

  @override
  String get rulePreviewTruncated => 'Gösterilenden daha fazla seri eşleşiyor.';

  @override
  String rulePreviewWouldFire(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Bu aralıkta $count olay açılırdı.',
      one: 'Bu aralıkta $count olay açılırdı.',
    );
    return '$_temp0';
  }

  @override
  String get rulePreviewWouldFireBand => 'alarmda olurdu';

  @override
  String get ruleSloFactor => 'Kat (×)';

  @override
  String get ruleSloFast => 'Hızlı pencere';

  @override
  String get ruleSloLong => 'Uzun pencere';

  @override
  String get ruleSloNoSlos =>
      'Henüz SLO yok: önce SLO\'lar sayfasından bir tane oluşturun.';

  @override
  String get ruleSloShort => 'Kısa pencere';

  @override
  String get ruleSloSlo => 'SLO';

  @override
  String get ruleSloSloHint => 'Hata bütçesi bu kuralla izlenecek hedef.';

  @override
  String get ruleSloSlow => 'Yavaş pencere';

  @override
  String get ruleSloWindowsHint =>
      'Bütçe her iki pencerede de `kat` değerinin üstünde tükeniyorsa alarm verilir.';

  @override
  String get ruleTypeHelpAnomaly =>
      'Bir sinyal sabit eşik yerine kendi yakın geçmişinin bandından çıkarsa alarm verir.';

  @override
  String get ruleTypeHelpApm =>
      'Bir servisin hata oranı, gecikmesi ya da Apdex değeri.';

  @override
  String get ruleTypeHelpApmError =>
      'Yeni bir hata grubu çıkınca veya çözülmüş bir grup geri dönünce alarm verir.';

  @override
  String get ruleTypeHelpApmNoData =>
      'Bir servis transaction raporlamayı bırakınca alarm verir.';

  @override
  String get ruleTypeHelpDiscovery =>
      'Keşfedilen bir servis kaybolunca ya da yeni bir port açılınca alarm verir.';

  @override
  String get ruleTypeHelpInventoryChange =>
      'Bir sunucuda port, kullanıcı, paket, servis ya da başka bir envanter öğesi eklenince, silinince veya değişince alarm verir.';

  @override
  String get ruleTypeHelpLogMatch =>
      'Metne ve önem derecesine uyan log kayıtlarını sayar.';

  @override
  String get ruleTypeHelpMetricThreshold =>
      'Bir metriği pencere üzerinde toplayıp eşikle karşılaştırır.';

  @override
  String get ruleTypeHelpNoData =>
      'Bir sunucu, metrik ya da log akışı raporlamayı bırakınca alarm verir.';

  @override
  String get ruleTypeHelpOql =>
      'Bir OQL sorgusunun tek değerini eşikle karşılaştırır; her FACET grubu ayrı bir seridir.';

  @override
  String get ruleTypeHelpSloBurn =>
      'Bir SLO\'nun hata bütçesi iki pencerede birden çok hızlı tükeniyorsa alarm verir.';

  @override
  String get ruleTypeUnavailable => 'yakında';

  @override
  String get navChannels => 'Kanallar';

  @override
  String get channelsEmpty => 'Bildirim kanalı yok.';

  @override
  String get channelsSearch => 'Kanal ara';

  @override
  String get channelsNoSecrets =>
      'Bu kurulumda sır anahtarı yok; kanallar saklanamaz ve denenemez.';

  @override
  String get channelTest => 'Test gönder';

  @override
  String channelTestOk(int ms) {
    return '$ms ms\'de ulaştı';
  }

  @override
  String channelTestFailedCode(int code, String error) {
    return '$code ile reddedildi: $error';
  }

  @override
  String channelTestFailed(String error) {
    return 'Ulaşmadı: $error';
  }

  @override
  String channelLastDelivery(String when) {
    return 'son $when';
  }

  @override
  String channelTelegramTopic(String chat, String topic) {
    return '$chat · konu $topic';
  }

  @override
  String get channelOff => 'kapalı';

  @override
  String channelDeleteBody(String name) {
    return '“$name” kanalına artık hiçbir şey gönderilmez; onu kullanan kurallar da göndermez.';
  }

  @override
  String get channelDeleteTitle => 'Kanal silinsin mi?';

  @override
  String get channelFormApiKey => 'API anahtarı';

  @override
  String get channelFormApiKeyHint =>
      'Uyarı oluşturma yetkisi olan Opsgenie API anahtarı';

  @override
  String get channelFormBotToken => 'Bot token\'ı';

  @override
  String get channelFormBotTokenHint =>
      'Bot oluşturduğunuzda @BotFather\'ın verdiği token';

  @override
  String get channelFormButtons => 'Güvenlik bulgularının altında düğmeler';

  @override
  String get channelFormButtonsHint =>
      'Bulguları sohbetten üstlenmeyi sağlar. openlog o zaman bu bot\'un mesajlarını okur ve aynı anda başka bir program okuyamaz; bu yüzden openlog\'a ait ayrı bir bot kullanın. Düğmelere kimin basabileceği Güvenlik → Ayarlar\'da belirlenir.';

  @override
  String get channelFormChatId => 'Sohbet kimliği';

  @override
  String get channelFormChatIdHelpDocs => 'Kılavuzun tamamı';

  @override
  String get channelFormChatIdHelpLink =>
      'Özel grup ya da kanalda bir mesajın bağlantısını kopyalayın. https://t.me/c/1234567890/57 için kimlik -1001234567890\'dır: -100 ve ilk sayı.';

  @override
  String get channelFormChatIdHelpStart =>
      'Botu içeri alın: özel sohbette Başlat\'a basın, gruba ekleyin ya da kanalda yönetici yapın. Herkese açık kanal ve grup için sayı gerekmez, @adı yeter.';

  @override
  String get channelFormChatIdHelpTitle => 'Sohbet kimliğini nasıl bulurum?';

  @override
  String get channelFormChatIdHelpUpdates =>
      'Diğer durumlarda bota bir mesaj yazın ve ne gördüğünü kılavuzdaki komutla Telegram\'a sorun; komut, token\'ı geçmişinize yazmaz. Kimlik, eksi işaretiyle birlikte chat.id değeridir.';

  @override
  String get channelFormChatIdHint =>
      'Bir sayı (gruplarda ve kanallarda negatif) ya da herkese açık kanalın @adı. Önce botu sohbete ekleyin.';

  @override
  String get channelFormCreate => 'Kanal oluştur';

  @override
  String get channelFormDelete => 'Sil';

  @override
  String get channelFormEdit => 'Düzenle';

  @override
  String get channelFormEnabled => 'Açık';

  @override
  String get channelFormGeneratedSecret =>
      'X-Openlog-Signature doğrulaması için HMAC gizli anahtarı';

  @override
  String get channelFormHmacHint => 'Oluşturulması için boş bırakın';

  @override
  String get channelFormHmacSecret => 'HMAC gizli anahtarı';

  @override
  String get channelFormLanguage => 'Mesajlarının dili';

  @override
  String get channelFormLanguageDefault => 'Organizasyonda seçilen';

  @override
  String get channelFormLanguageHint =>
      'Seçilmezse güvenlik mesajları Güvenlik, Ayarlar\'daki dilde gelir; diğer alarmlar İngilizcedir.';

  @override
  String get channelFormName => 'Ad';

  @override
  String get channelFormNew => 'Yeni kanal';

  @override
  String get channelFormPriority => 'Öncelik';

  @override
  String get channelFormPriorityAuto => 'Önem derecesinden (P1/P3/P5)';

  @override
  String get channelFormReadOnly =>
      'Kanalları yalnızca yöneticiler oluşturabilir, değiştirebilir ve test edebilir.';

  @override
  String get channelFormRegion => 'Bölge';

  @override
  String get channelFormResponderTeam => 'Sorumlu ekip';

  @override
  String get channelFormRoutingKey => 'Entegrasyon anahtarı';

  @override
  String get channelFormRoutingKeyHint =>
      'PagerDuty servisinin Events API v2 entegrasyon anahtarı';

  @override
  String get channelFormSave => 'Kanalı kaydet';

  @override
  String get channelFormSaveAndTest => 'Kaydet ve test gönder';

  @override
  String get channelFormSmtpFrom => 'Gönderen adresi';

  @override
  String get channelFormSmtpHost => 'SMTP sunucusu';

  @override
  String get channelFormSmtpOverride => 'Farklı bir SMTP sunucusu kullan';

  @override
  String get channelFormSmtpPassword => 'SMTP parolası';

  @override
  String get channelFormSmtpPort => 'SMTP portu';

  @override
  String get channelFormSmtpTls => 'TLS';

  @override
  String get channelFormSmtpUsername => 'SMTP kullanıcı adı';

  @override
  String get channelFormTags => 'Etiketler';

  @override
  String get channelFormTagsHint =>
      'Virgülle ayrılmış; openlog her zaman openlog ve severity:<derece> ekler.';

  @override
  String get channelFormTesting => 'Kaydediliyor ve test gönderiliyor…';

  @override
  String get channelFormThreadId => 'Konu kimliği';

  @override
  String get channelFormThreadIdHint =>
      'İsteğe bağlı: konuları açık bir grubun konusu';

  @override
  String get channelFormTo => 'Alıcılar';

  @override
  String get channelFormToHint => 'Virgülle ayrılmış e-posta adresleri';

  @override
  String get channelFormType => 'Tür';

  @override
  String get channelFormTypesEmail => 'E-posta';

  @override
  String get channelFormTypesOpsgenie => 'Opsgenie';

  @override
  String get channelFormTypesPagerduty => 'PagerDuty';

  @override
  String get channelFormTypesSlack => 'Slack';

  @override
  String get channelFormTypesTeams => 'Microsoft Teams';

  @override
  String get channelFormTypesTelegram => 'Telegram';

  @override
  String get channelFormTypesWebhook => 'Webhook';

  @override
  String get channelFormUrl => 'Webhook URL\'si';

  @override
  String channelFormUrlKeep(String hint) {
    return 'Kayıtlı: $hint. Korumak için boş bırakın.';
  }

  @override
  String get sessionsTitle => 'Açık oturumlar';

  @override
  String get sessionsThisDevice => 'bu cihaz';

  @override
  String get sessionsBrowser => 'tarayıcı';

  @override
  String sessionsLastSeen(String when) {
    return 'son kullanım $when';
  }

  @override
  String sessionsExpires(String when) {
    return '$when doluyor';
  }

  @override
  String get sessionsEnd => 'Sonlandır';

  @override
  String get sessionsEndTitle => 'Bu oturum sonlandırılsın mı?';

  @override
  String get sessionsEndBody =>
      'Orada açık olan ne varsa çıkış yapmış olur. Artık sizde olmayan bir cihazsa yapılacak şey budur.';

  @override
  String get sessionsNone => 'Başka oturum yok.';

  @override
  String sessionsFailed(String detail) {
    return 'Oturumlar okunamadı: $detail';
  }

  @override
  String get logsService => 'Servis';

  @override
  String get logsScopedTrace => 'Bu isteğin logları';

  @override
  String get logsScopedPod => 'Bu pod\'un logları';

  @override
  String get logsScopedContainer => 'Bu container\'ın logları';

  @override
  String get logsScopedAll =>
      'Her seviye; bir isteğin logları zaten onun hepsidir.';

  @override
  String get logsOpenForTrace => 'Loglar';

  @override
  String get logsEmptyScoped => 'Buna dair bir log yok.';

  @override
  String get navMutes => 'Susturmalar';

  @override
  String get mutesEmpty => 'Susturulmuş bir şey yok.';

  @override
  String get mutesSearch => 'Susturma ara';

  @override
  String get mutesActive => 'şu an susturuyor';

  @override
  String mutesUpcoming(String when) {
    return '$when başlıyor';
  }

  @override
  String mutesUntil(String when) {
    return '$when kadar';
  }

  @override
  String get mutesEnd => 'Şimdi bitir';

  @override
  String get mutesEndTitle => 'Bu susturma bitirilsin mi?';

  @override
  String get mutesEndBody =>
      'Bunun susturduğu ne varsa alarmlar hemen yeniden çalışmaya başlar.';

  @override
  String get mutesNew => 'Alarmları sustur';

  @override
  String get mutesNewName => 'Neden';

  @override
  String get mutesNewNameHint => 'ör. checkout deploy\'u';

  @override
  String get mutesFor => 'süre';

  @override
  String get mutesCreate => 'Sustur';

  @override
  String get mutesAllRules => 'her kural';

  @override
  String mutesSomeRules(int count) {
    return '$count kural';
  }

  @override
  String get mutesRecurring => 'tekrarlayan';

  @override
  String get mutesDuration30m => '30 dk';

  @override
  String get mutesDuration1h => '1 saat';

  @override
  String get mutesDuration2h => '2 saat';

  @override
  String get mutesDuration4h => '4 saat';

  @override
  String get rightNow => 'birazdan';

  @override
  String inMinutes(int count) {
    return '$count dk sonra';
  }

  @override
  String inHours(int count) {
    return '$count sa sonra';
  }

  @override
  String inDays(int count) {
    return '$count gün sonra';
  }

  @override
  String get navRoutes => 'Yönlendirme';

  @override
  String get routesEmpty =>
      'Yönlendirme kuralı yok; her olay kuralın kendi kanallarına gider.';

  @override
  String get routesOrder =>
      'Bu sırayla denenir; ilk eşleşen kazanır. Sıralamak için sürükleyin.';

  @override
  String get routesDefault => 'varsayılan';

  @override
  String get routesOff => 'kapalı';

  @override
  String routesChannels(int count) {
    return '$count kanal';
  }

  @override
  String get routesMatchAll => 'her şeye uyar';

  @override
  String routesSeverities(String list) {
    return 'önem $list';
  }

  @override
  String routesServices(String list) {
    return 'servis $list';
  }

  @override
  String routesTypes(String list) {
    return 'tür $list';
  }

  @override
  String routesLabels(int count) {
    return '$count etiket koşulu';
  }

  @override
  String routesWindow(String start, String end, String tz) {
    return '$start–$end $tz';
  }

  @override
  String routeDeleteBody(String name) {
    return '“$name” kuralına uyan olaylar bir sonraki kurala geçer.';
  }

  @override
  String get routeDeleteTitle => 'Yönlendirme kuralı silinsin mi?';

  @override
  String get routeFormAddLabel => 'Eşleştirici ekle';

  @override
  String get routeFormAddService => 'Listeden servis ekle';

  @override
  String get routeFormChannels => 'Kanallar';

  @override
  String get routeFormChannelsHint => 'Önce bir bildirim kanalı oluşturun.';

  @override
  String get routeFormConditions => 'Koşullar';

  @override
  String get routeFormCreate => 'Yönlendirme kuralı oluştur';

  @override
  String get routeFormDays => 'Günler';

  @override
  String get routeFormDescription =>
      'Bir olayın hangi kanallara gideceğine eşleşen ilk kural karar verir. Hiçbiri eşleşmezse alarm kuralının kendi kanalları bildirilir.';

  @override
  String get routeFormEnabled => 'Açık';

  @override
  String get routeFormEndTime => 'Bitiş (yerel saat)';

  @override
  String get routeFormEndTimeHint => 'Başlangıçtan önceyse ertesi gün.';

  @override
  String get routeFormIsDefault => 'Varsayılan kural (her olayla eşleşir)';

  @override
  String routeFormLabelName(String n) {
    return '$n. etiket';
  }

  @override
  String routeFormLabelOp(String n) {
    return '$n. operatör';
  }

  @override
  String routeFormLabelValue(String n) {
    return '$n. değer';
  }

  @override
  String get routeFormLabels => 'Etiket eşleştiricileri';

  @override
  String get routeFormName => 'Ad';

  @override
  String get routeFormNew => 'Yeni yönlendirme kuralı';

  @override
  String get routeFormReadOnly =>
      'Yönlendirme kurallarını yalnızca yöneticiler oluşturabilir, değiştirebilir ve sıralayabilir.';

  @override
  String routeFormRemoveLabel(String n) {
    return '$n. eşleştiriciyi kaldır';
  }

  @override
  String get routeFormRuleTypes => 'Kural türleri';

  @override
  String get routeFormSave => 'Kuralı kaydet';

  @override
  String get routeFormServices => 'Servisler';

  @override
  String get routeFormServicesHint =>
      'Virgülle ayrılmış servis adları; boş = tüm servisler.';

  @override
  String get routeFormSeverities => 'Önem dereceleri';

  @override
  String get routeFormStartTime => 'Başlangıç (yerel saat)';

  @override
  String get routeFormTimeWindowToggle =>
      'Yalnızca belirli bir zaman aralığında';

  @override
  String get routeFormTimezone => 'Saat dilimi';

  @override
  String get calendarsTitle => 'Tatil takvimleri';

  @override
  String get calendarsAbout =>
      'Tekrarlayan susturmaların atladığı adlandırılmış tarih listeleri, örneğin resmi tatiller.';

  @override
  String get calendarsEmpty => 'Tatil takvimi yok.';

  @override
  String get calendarsNew => 'Yeni tatil takvimi';

  @override
  String get calendarsName => 'Ad';

  @override
  String get calendarsDescription => 'Açıklama';

  @override
  String get calendarsDates => 'Tarihler';

  @override
  String get calendarsDatesHint =>
      'Her satıra bir tane: tek tarih için YYYY-AA-GG, her yıl için AA-GG.';

  @override
  String calendarsInvalid(String list) {
    return 'Geçersiz tarihler: $list';
  }

  @override
  String calendarsCount(int count) {
    return '$count tarih';
  }

  @override
  String calendarsSummary(int count, int mutes) {
    return '$count tarih, $mutes susturmada kullanılıyor';
  }

  @override
  String get calendarsCreate => 'Oluştur';

  @override
  String get calendarsSave => 'Kaydet';

  @override
  String get calendarsEdit => 'Düzenle';

  @override
  String get calendarsDelete => 'Sil';

  @override
  String calendarsDeleteTitle(String name) {
    return '$name silinsin mi?';
  }

  @override
  String get calendarsDeleteBody =>
      'Takvim silinir; onu kullanan susturma yok.';

  @override
  String calendarsDeleteInUse(int count) {
    return '$count susturma bu takvimi kullanıyor; sunucu onlar varken silmeyi reddeder.';
  }

  @override
  String get mutesCalendars => 'Tatil takvimleri';

  @override
  String get deliveriesTitle => 'Teslimat günlüğü';

  @override
  String deliveriesFor(String channel) {
    return '$channel teslimatları';
  }

  @override
  String get deliveriesEmpty => 'Bu filtreyle teslimat yok.';

  @override
  String get deliveriesAll => 'Hepsi';

  @override
  String get deliveriesOpen => 'Teslimat günlüğü';

  @override
  String deliveryForRule(String rule) {
    return 'kural: $rule';
  }

  @override
  String deliveryAttempt(int attempt, String status, int ms) {
    return '$attempt. deneme: $status, $ms ms';
  }

  @override
  String get deliveryAttemptOk => 'başarılı';

  @override
  String get deliveryAttemptFailed => 'başarısız';

  @override
  String get templatesTitle => 'Yeni kural';

  @override
  String get templatesAll => 'Hepsi';

  @override
  String get templatesHosts => 'Sunucular';

  @override
  String get templatesContainers => 'Container\'lar';

  @override
  String get templatesApm => 'APM';

  @override
  String get templatesIntegrations => 'Entegrasyonlar';

  @override
  String get templatesKubernetes => 'Kubernetes';

  @override
  String get templatesSynthetics => 'Sentetik kontroller';

  @override
  String get syntheticCreateAlert => 'Alarm kur';

  @override
  String get syntheticSummaryTitle => 'Çalışma oranı ve gecikme';

  @override
  String get syntheticSeriesEmpty => 'Bu aralıkta henüz koşu yok.';

  @override
  String get syntheticLocationsTitle => 'Konumlar';

  @override
  String get syntheticFailuresTitle => 'Son başarısız koşular';

  @override
  String get syntheticFailuresEmpty => 'Bu aralıkta başarısız koşu yok.';

  @override
  String get syntheticLastRun => 'Son koşu';

  @override
  String get syntheticNextRun => 'Sonraki koşu';

  @override
  String get syntheticNever => 'hiç';

  @override
  String get syntheticInterval => 'Aralık';

  @override
  String get syntheticSecretHeaders => 'Değeri gizli başlıklar';

  @override
  String get syntheticTimeout => 'Zaman aşımı';

  @override
  String get syntheticUptime => 'Çalışma oranı';

  @override
  String get syntheticRuns => 'Koşu';

  @override
  String get syntheticFailureCount => 'Başarısız';

  @override
  String get syntheticAvg => 'Ortalama';

  @override
  String get syntheticP95 => 'p95';

  @override
  String get syntheticP99 => 'p99';

  @override
  String get syntheticStateUp => 'Çalışıyor';

  @override
  String get syntheticStateDown => 'Çalışmıyor';

  @override
  String get syntheticStateUnknown => 'Bilinmiyor';

  @override
  String get syntheticAssertionContains => 'Gövde şunu içerir';

  @override
  String get syntheticAssertionJsonPath => 'JSON yolu şuna eşit';

  @override
  String get syntheticAssertionNone => 'Yok';

  @override
  String get syntheticAssertionNotContains => 'Gövde şunu içermez';

  @override
  String get syntheticCheckAssertionPath =>
      'data.items.0.status gibi noktalı bir yol girin.';

  @override
  String get syntheticCheckAssertionValue => 'Bu doğrulama için zorunlu.';

  @override
  String get syntheticCheckExpectedStatus =>
      '100 ile 599 arasında en fazla 10 durum kodu girin.';

  @override
  String get syntheticCheckHeaders =>
      'Her satıra bir başlık, Ad: değer biçiminde girin.';

  @override
  String get syntheticCheckHostPort =>
      'host:port girin, örn. shop.example.com:443.';

  @override
  String get syntheticCheckHostname => 'shop.example.com gibi bir ad girin.';

  @override
  String get syntheticCheckInterval =>
      '5 ile 86400 saniye arasında bir değer girin.';

  @override
  String get syntheticCheckRequired => 'Zorunlu.';

  @override
  String get syntheticCheckTimeout =>
      '500 ile 60000 milisaniye arasında, aralıktan uzun olmayan bir değer girin.';

  @override
  String get syntheticCheckUrl =>
      'Kimlik bilgisi içermeyen bir http veya https adresi girin.';

  @override
  String get syntheticCheckWarningDays =>
      '0 ile 365 arasında tam bir gün sayısı girin.';

  @override
  String syntheticDeleteBody(String name) {
    return '“$name” artık çalıştırılmaz.';
  }

  @override
  String get syntheticDeleteTitle => 'Kontrol silinsin mi?';

  @override
  String get syntheticFormAssertionPath => 'JSON yolu';

  @override
  String get syntheticFormAssertionPathHint => 'Örneğin data.items.0.status';

  @override
  String get syntheticFormAssertionType => 'Gövde doğrulaması';

  @override
  String get syntheticFormAssertionValue => 'Beklenen değer';

  @override
  String get syntheticFormAssertionValueHint =>
      'JSON yolunda boş bırakılırsa yalnızca yolun bulunması yeterlidir';

  @override
  String get syntheticFormBody => 'İstek gövdesi';

  @override
  String get syntheticFormCreate => 'Kontrol oluştur';

  @override
  String get syntheticFormCreateTitle => 'Yeni kontrol';

  @override
  String get syntheticFormDnsExpected => 'Beklenen yanıtlar';

  @override
  String get syntheticFormDnsExpectedHint =>
      'Virgülle ayrılır. Boş bırakılırsa her yanıt kabul edilir; aksi halde listelenen her yanıt çözülmelidir.';

  @override
  String get syntheticFormEditTitle => 'Kontrolü düzenle';

  @override
  String get syntheticFormEnabled => 'Etkin';

  @override
  String get syntheticFormEnabledHint =>
      'Duraklatılan kontrol geçmişini korur ama çalıştırılmaz.';

  @override
  String get syntheticFormExpectedStatus => 'Beklenen durum kodları';

  @override
  String get syntheticFormExpectedStatusHint =>
      'Virgülle ayırın; başka bir kodda koşu başarısız sayılır';

  @override
  String get syntheticFormHeaders => 'İstek başlıkları';

  @override
  String get syntheticFormHeadersHint =>
      'Her satıra bir tane, Ad: değer biçiminde. Token gibi değerler saklanır ve bir daha gösterilmez; değiştirmek için başlığı yeniden girin.';

  @override
  String get syntheticFormHostPort => 'Sunucu ve port';

  @override
  String get syntheticFormHostPortHint =>
      'host:port — port açıkça yazılır, böylece kontrol yazdığınız şeyi ifade eder (örn. shop.example.com:443).';

  @override
  String get syntheticFormHostname => 'Alan adı';

  @override
  String get syntheticFormHostnameHint =>
      'Çözülecek ad; şema ya da yol olmadan.';

  @override
  String get syntheticFormInterval => 'Aralık';

  @override
  String get syntheticFormIntervalHint => '5 saniye ile 1 gün arası';

  @override
  String get syntheticFormMethod => 'Yöntem';

  @override
  String get syntheticFormName => 'Ad';

  @override
  String get syntheticFormRecordType => 'Kayıt';

  @override
  String get syntheticFormSave => 'Kaydet';

  @override
  String get syntheticFormSecretHeaderRemove => 'Kaldır';

  @override
  String syntheticFormSecretHeaderRemoveLabel(String name) {
    return '$name başlığını kaldır';
  }

  @override
  String get syntheticFormSecretHeaderSet => 'ayarlı, değeri gösterilmez';

  @override
  String get syntheticFormTimeout => 'Zaman aşımı (ms)';

  @override
  String get syntheticFormTimeoutHint => '500–60000 ve aralıktan uzun olmamalı';

  @override
  String get syntheticFormType => 'Kontrol türü';

  @override
  String get syntheticFormUrl => 'Adres';

  @override
  String get syntheticFormWarningDays => 'Kaç gün önce uyar';

  @override
  String get syntheticFormWarningDaysHint =>
      'Sertifikanın süresi bu kadar gün içinde dolacaksa kontrol başarısız olur; böylece alarm kesintiden önce gelir. 0 = yalnızca süresi dolmuş sertifika başarısız sayılır.';

  @override
  String get syntheticKindDns => 'DNS kaydı';

  @override
  String get syntheticKindHintDns =>
      'Adı çözer ve yanıtı beklediğinizle karşılaştırır.';

  @override
  String get syntheticKindHintHttp =>
      'Bir URL\'yi ister; durum kodunu, gövdeyi ve süreyi denetler.';

  @override
  String get syntheticKindHintTcp =>
      'Porta bağlantı açıp kapatır; sokete hiçbir şey yazılmaz.';

  @override
  String get syntheticKindHintTls =>
      'El sıkışmayı tamamlar; sertifika süresi dolmuşsa, güvenilmiyorsa ya da yakında dolacaksa başarısız olur.';

  @override
  String get syntheticKindHttp => 'HTTP isteği';

  @override
  String get syntheticKindTcp => 'TCP portu';

  @override
  String get syntheticKindTls => 'TLS sertifikası';

  @override
  String get syntheticNew => 'Yeni kontrol';

  @override
  String get templatesEmpty => 'Bu kategoride hazır kural yok.';

  @override
  String get templatesSetUp => 'Kur';

  @override
  String get templatesPreview => 'Önizle';

  @override
  String get templatesCreate => 'Kuralı oluştur';

  @override
  String get templatesCustomize => 'Düzenleyicide özelleştir';

  @override
  String templatesCreated(String name) {
    return '$name oluşturuldu.';
  }

  @override
  String templatesWouldFire(int count) {
    return 'Son 6 saatte $count kez tetiklenirdi.';
  }

  @override
  String get templatesNoData => 'Son 6 saatte bu kuralın bakacağı veri yok.';

  @override
  String templatesThreshold(String value) {
    return 'Eşik: $value';
  }

  @override
  String templatesOneSeries(int count) {
    return '$count seriden en çok tetikleneni çizildi.';
  }

  @override
  String templatesReference(String metric, String value) {
    return '$metric şu an $value; eşik bunun oranı olarak hesaplandı.';
  }

  @override
  String get templatesRequired => 'Zorunlu.';

  @override
  String get templatesNumber => 'Bir sayı girin.';

  @override
  String templatesRange(String min, String max) {
    return '$min ile $max arasında olmalı.';
  }

  @override
  String get templatesSeconds => 'sn';

  @override
  String get templatesPerSecond => '/sn';

  @override
  String get rulesNew => 'Yeni kural';

  @override
  String templatesUnavailable(String list) {
    return 'Kullanılamayan kural türleri: $list';
  }

  @override
  String templatesPercent(String value) {
    return '%$value';
  }

  @override
  String get navErrors => 'Hatalar';

  @override
  String get errorsSearch => 'Hata ara';

  @override
  String get errorsSort => 'Sırala';

  @override
  String get errorsSortCount => 'Adede göre';

  @override
  String get errorsSortLastSeen => 'Son görülmeye göre';

  @override
  String get errorsSortFirstSeen => 'İlk görülmeye göre';

  @override
  String get errorsAll => 'Hepsi';

  @override
  String get errorsUnresolved => 'Açık';

  @override
  String get errorsResolved => 'Çözüldü';

  @override
  String get errorsIgnored => 'Yoksayıldı';

  @override
  String get errorsRegressed => 'Geri geldi';

  @override
  String get errorsNoWorkflow =>
      'Bu kurulumda hata iş akışı yok (PostgreSQL gerekir); her grup açık görünür.';

  @override
  String errorsCount(int count) {
    return '$count kez';
  }

  @override
  String errorsCountOfTotal(int count, int total) {
    return 'Bu aralıkta $count, saklama süresi boyunca $total kez';
  }

  @override
  String errorsFirstSeen(String when) {
    return 'ilk $when';
  }

  @override
  String errorsResolvedIn(String version) {
    return '$version sürümünde çözüldü';
  }

  @override
  String errorsRegressions(int count) {
    return '$count kez geri geldi';
  }

  @override
  String get errorsLastTrace => 'Son trace\'i aç';

  @override
  String get errorsResolve => 'Çözüldü';

  @override
  String get errorsResolveInVersion => 'Sürümde çözüldü…';

  @override
  String get errorsVersion => 'Sürüm';

  @override
  String get errorsVersionHint =>
      'Bu sürümden sonra yeniden görülürse grup kendiliğinden açılır.';

  @override
  String get errorsIgnore => 'Yoksay';

  @override
  String get errorsReopen => 'Yeniden aç';

  @override
  String get errorsComments => 'Yorumlar';

  @override
  String get errorsNoComments => 'Yorum yok.';

  @override
  String get errorsComment => 'Yorum';

  @override
  String get errorsCommentTooLong => 'Yorum çok uzun.';

  @override
  String get errorsSend => 'Gönder';

  @override
  String get errorsDeleteComment => 'Yorumu sil';

  @override
  String get agentsTitle => 'Agent sürümleri';

  @override
  String get agentsSearch => 'Servis, agent ya da sürüm ara';

  @override
  String get agentsEmpty => 'Bu süzgeçle agent yok.';

  @override
  String get agentsOutdatedOnly => 'Yalnızca geride olanlar';

  @override
  String agentsLatest(String version, String channel) {
    return 'En yeni sürüm $version ($channel)';
  }

  @override
  String get agentsNoCatalog =>
      'Sürüm kataloğu okunamadı; durumlar bilinmiyor.';

  @override
  String get agentsOk => 'güncel';

  @override
  String get agentsOutdated => 'eski';

  @override
  String get agentsUnsupported => 'desteklenmiyor';

  @override
  String get agentsThirdParty => 'üçüncü taraf';

  @override
  String get agentsUnknown => 'bilinmiyor';

  @override
  String agentsInstances(int count) {
    return '$count örnek';
  }

  @override
  String get servicesAgents => 'Agent sürümleri';

  @override
  String get tracesFilters => 'Süzgeçler';

  @override
  String get tracesTransaction => 'Transaction';

  @override
  String get tracesMinMs => 'En az ms';

  @override
  String get tracesMaxMs => 'En çok ms';

  @override
  String get tracesAttributes => 'Öznitelikler';

  @override
  String get tracesAttributesHint =>
      'anahtar=değer, boşlukla ayrılmış; en fazla 10 tane.';

  @override
  String get tracesErrorsOnly => 'Yalnızca hatalılar';

  @override
  String get tracesSearch => 'Ara';

  @override
  String get serviceTabTraces => 'Trace\'ler';

  @override
  String get samplingTitle => 'Örnekleme';

  @override
  String get samplingOffHere =>
      'Bu sunucuda kuyruk örnekleme kapalı; ilke saklanır ama uygulanmaz.';

  @override
  String get samplingDefault =>
      'Kayıtlı ilke yok; sunucunun varsayılanı gösteriliyor.';

  @override
  String samplingUpdated(String when, String email) {
    return '$when, $email tarafından güncellendi';
  }

  @override
  String get samplingEnabled => 'İlke etkin';

  @override
  String get samplingEnabledHint =>
      'Kapalıyken her trace saklanır; ilke durur ama hiçbir şeyi elemez.';

  @override
  String get samplingBaseline => 'Taban oran';

  @override
  String get samplingBaselineHint =>
      'Hiçbir kurala uymayan izlerden saklanan oran.';

  @override
  String get samplingMaxSpans => 'Saniyede en çok span';

  @override
  String get samplingMaxSpansHint =>
      'Örnekleyici örneği başına; 0 sınırsız demek.';

  @override
  String get samplingPercentRange => '0 ile 100 arasında bir yüzde girin.';

  @override
  String get samplingRules => 'Kurallar';

  @override
  String get samplingOrder =>
      'Sırayla denenir; ilk uyan kuralın oranı geçerli olur. Sıralamak için sürükleyin.';

  @override
  String get samplingNoRules => 'Kural yok; her trace taban orana tabi.';

  @override
  String get samplingAddRule => 'Kural ekle';

  @override
  String get samplingEditRule => 'Kuralı düzenle';

  @override
  String get samplingRuleName => 'Ad';

  @override
  String get samplingRuleType => 'Tür';

  @override
  String get samplingRuleRatio => 'Saklama oranı';

  @override
  String get samplingRuleThreshold => 'Eşik (ms)';

  @override
  String get samplingRuleServices => 'Servisler';

  @override
  String get samplingRuleServicesHint => 'Virgülle ayrılmış.';

  @override
  String get samplingRuleService => 'Servis (isteğe bağlı)';

  @override
  String get samplingRuleServiceHint =>
      'Doldurulursa kural yalnızca bu servisin span\'lerine bakar.';

  @override
  String get samplingRuleRoute => 'Rota';

  @override
  String get samplingRuleRouteHint =>
      'http.route üzerinde glob; sonda * önek eşleşmesi.';

  @override
  String get samplingRuleKey => 'Öznitelik anahtarı';

  @override
  String get samplingRuleValue => 'Değer (isteğe bağlı)';

  @override
  String get samplingRuleValueHint =>
      'Boş bırakılırsa anahtarın var olması yeter.';

  @override
  String get samplingTypeError => 'hatalı trace\'ler';

  @override
  String get samplingTypeLatency => 'yavaş trace\'ler';

  @override
  String get samplingTypeService => 'servise göre';

  @override
  String get samplingTypeRoute => 'rotaya göre';

  @override
  String get samplingTypeAttribute => 'özniteliğe göre';

  @override
  String samplingOverMs(int ms) {
    return '$ms ms üstü';
  }

  @override
  String samplingKeepRatio(String percent) {
    return '%$percent saklanır';
  }

  @override
  String samplingMatched(String percent) {
    return 'son tahminde trace\'lerin %$percent\'i uydu';
  }

  @override
  String get samplingEstimate => 'Tahmin et';

  @override
  String get samplingSave => 'Kaydet';

  @override
  String samplingKeeps(String traces, String spans) {
    return 'Trace\'lerin %$traces\'i, span\'lerin %$spans\'i saklanırdı.';
  }

  @override
  String samplingExamined(int count, int minutes) {
    return 'Son $minutes dakikadaki $count trace incelendi.';
  }

  @override
  String get samplingNoRateLimit => 'Hız sınırı bu tahmine dahil değil.';

  @override
  String get samplingConflict =>
      'Siz düzenlerken başkası kaydetti; yeniden yükleyip tekrar deneyin.';

  @override
  String get samplingUnavailable =>
      'Bu kurulumda örnekleme ilkesi saklanamıyor.';

  @override
  String get serviceTabMap => 'Harita';

  @override
  String get mapEmpty =>
      'Bu aralıkta bu servise giden ya da bu servisten çıkan çağrı yok.';

  @override
  String get mapIncoming => 'Bunu çağıranlar';

  @override
  String get mapIncomingHint => 'Bu servise istek gönderen servisler.';

  @override
  String get mapOutgoing => 'Bunun çağırdıkları';

  @override
  String get mapOutgoingHint =>
      'Bu servisin bağımlı olduğu servisler, veritabanları ve dış adresler.';

  @override
  String get mapKindDb => 'veritabanı';

  @override
  String get mapKindExternal => 'dış';

  @override
  String get mapKindMessaging => 'kuyruk';

  @override
  String mapCalls(int count) {
    return '$count çağrı';
  }

  @override
  String mapErrorRate(String percent) {
    return '%$percent hata';
  }

  @override
  String mapP95(String ms) {
    return 'p95 $ms ms';
  }

  @override
  String mapAvg(String ms) {
    return 'ort $ms ms';
  }

  @override
  String get mapOnPath => 'bu yolda';

  @override
  String mapPathOf(String transaction, int count) {
    return '$transaction transaction\'ının $count trace\'inden geçtiği bağımlılıklar işaretli.';
  }

  @override
  String get mapPathClear => 'Transaction işaretini kaldır';

  @override
  String get mapShowPath => 'Bu transaction\'ın yolunu göster';

  @override
  String get navTemplates => 'Şablonlar';

  @override
  String get navOverview => 'Genel bakış';

  @override
  String get overviewTitle => 'Genel bakış';

  @override
  String get overviewRange1h => 'Son 1 saat';

  @override
  String get overviewRange24h => 'Son 24 saat';

  @override
  String get overviewRange7d => 'Son 7 gün';

  @override
  String get overviewStatusOk => 'Her şey yolunda';

  @override
  String get overviewStatusOkDetail =>
      'Açık olay yok, çalışmayan bir şey yok, süresi geçen bir iş yok.';

  @override
  String get overviewStatusPartial => 'Acil bir şey yok ama her şey bilinmiyor';

  @override
  String overviewStatusAttention(int count) {
    return '$count şeye bakmak gerekiyor';
  }

  @override
  String get overviewStatusRest => 'Geri kalan her şey yolunda.';

  @override
  String get overviewStatusTaken => 'Geri kalanla ilgilenen biri var.';

  @override
  String get overviewStatusNew => 'Henüz veri yok';

  @override
  String get overviewStatusNewDetail =>
      'Bir makine ya da uygulama veri gönderir göndermez durumu burada yazar.';

  @override
  String overviewStatusCountsIncident(int count) {
    return '$count açık olay';
  }

  @override
  String overviewStatusCountsAnomaly(int count) {
    return '$count ani değişim';
  }

  @override
  String overviewStatusCountsAttack(int count) {
    return '$count süren saldırı';
  }

  @override
  String overviewStatusCountsFinding(int count) {
    return '$count kritik ya da süresi dolan bulgu';
  }

  @override
  String overviewStatusCountsHostSilent(int count) {
    return '$count sessiz sunucu';
  }

  @override
  String overviewStatusCountsDisk(int count) {
    return '$count dolan disk';
  }

  @override
  String overviewStatusCountsCheck(int count) {
    return '$count başarısız kontrol';
  }

  @override
  String overviewStatusCountsJob(int count) {
    return '$count sorunlu iş';
  }

  @override
  String overviewStatusCountsBackup(int count) {
    return 'openlog\'un kendi yedeği';
  }

  @override
  String overviewStatusCountsSlo(int count) {
    return '$count bitmek üzere olan hata payı';
  }

  @override
  String overviewStatusSensor(String name, String time, int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other:
          '$count sunucunun güvenlik sensörü sessiz; $name $time önce sustu.',
      one: '$name sunucusunun güvenlik sensörü $time önce sustu.',
    );
    return '$_temp0';
  }

  @override
  String overviewStatusUnread(String parts) {
    return 'Şu an okunamadı: $parts.';
  }

  @override
  String get overviewStatusPartsHosts => 'sunucular';

  @override
  String get overviewStatusPartsIncidents => 'olaylar';

  @override
  String get overviewStatusPartsAnomalies => 'ani değişimler';

  @override
  String get overviewStatusPartsDisks => 'diskler';

  @override
  String get overviewStatusPartsSecurity => 'güvenlik';

  @override
  String get overviewStatusPartsChecks => 'kontroller';

  @override
  String get overviewStatusPartsJobs => 'zamanlanmış işler';

  @override
  String get overviewStatusPartsSlos => 'hata payları';

  @override
  String get overviewStatusPartsBackup => 'yedek';

  @override
  String get overviewTimeNow => 'şimdi';

  @override
  String overviewTimeMinutes(int n) {
    return '$n dk';
  }

  @override
  String overviewTimeHours(int n) {
    return '$n sa';
  }

  @override
  String overviewTimeDays(int count) {
    return '$count gün';
  }

  @override
  String overviewUpdated(String time) {
    return '$time itibarıyla';
  }

  @override
  String overviewAll(int count) {
    return '$count satırın hepsini göster';
  }

  @override
  String get overviewFewer => 'Daha az göster';

  @override
  String get overviewFailed =>
      'Bu bölüm şu an okunamadı. Sayfanın geri kalanı güncel.';

  @override
  String get overviewChartFailed => 'Şu an okunamadı.';

  @override
  String get overviewChartEmpty => 'Bu aralıkta veri yok';

  @override
  String get overviewFirstTitle => 'Önce bunlar';

  @override
  String overviewFirstSince(String time) {
    return 'başlangıç $time';
  }

  @override
  String overviewFirstAfter(String time, String service, String version) {
    return '$service $version yayına alındıktan $time sonra başladı';
  }

  @override
  String overviewFirstTakenBy(String name) {
    return '$name ilgileniyor';
  }

  @override
  String get overviewFirstTaken => 'üstlenildi ya da susturuldu';

  @override
  String overviewFirstMore(String names, int count) {
    return '$names ve $count tane daha';
  }

  @override
  String get overviewFirstSeverityCritical => 'Kritik';

  @override
  String get overviewFirstSeverityWarning => 'Uyarı';

  @override
  String overviewFirstIncidents(int count, String name) {
    return '$count olay: $name';
  }

  @override
  String overviewFirstAnomalyUp(String name, String signal, String ratio) {
    return '$name: $signal normalin $ratio katı';
  }

  @override
  String overviewFirstAnomalyDown(String name, String signal, String share) {
    return '$name: $signal normalden $share düşük';
  }

  @override
  String overviewFirstAnomalies(int count) {
    return '$count ani değişim';
  }

  @override
  String overviewFirstAttack(String name, String title) {
    return '$name sunucusuna saldırı: $title';
  }

  @override
  String overviewFirstAttacks(int count) {
    return '$count saldırı sürüyor';
  }

  @override
  String overviewFirstFindings(int count) {
    return '$count bulgu kritik ya da süresi doluyor';
  }

  @override
  String get overviewFirstDueOverdue => 'düzeltme süresi geçti';

  @override
  String get overviewFirstDueToday => 'düzeltme süresi bugün doluyor';

  @override
  String get overviewFirstDueTomorrow => 'düzeltme süresi yarın doluyor';

  @override
  String overviewFirstHostSilent(String name) {
    return '$name veri göndermiyor';
  }

  @override
  String overviewFirstHostsSilent(int count) {
    return '$count sunucu veri göndermiyor';
  }

  @override
  String overviewFirstDisk(String name, String mount, String used) {
    return '$name: $mount diski $used dolu';
  }

  @override
  String overviewFirstDisks(int count) {
    return '$count disk doluyor';
  }

  @override
  String overviewFirstFull(String time) {
    return 'Bu hızla $time sonra dolar';
  }

  @override
  String overviewFirstCheck(String name) {
    return 'Kontrol başarısız: $name';
  }

  @override
  String overviewFirstChecks(int count) {
    return '$count kontrol başarısız';
  }

  @override
  String overviewFirstJobLate(String name) {
    return 'İş haber vermedi: $name';
  }

  @override
  String overviewFirstJobFailed(String name) {
    return 'İş başarısız oldu: $name';
  }

  @override
  String overviewFirstJobs(int count) {
    return '$count iş başarısız oldu ya da haber vermedi';
  }

  @override
  String get overviewFirstBackupLate => 'openlog\'un yakın tarihli yedeği yok';

  @override
  String get overviewFirstBackupRestoreTest =>
      'openlog\'un yedeği denemede geri yüklenemedi';

  @override
  String overviewFirstSlo(String name, String used) {
    return '$name: hata payının $used kadarı kullanıldı';
  }

  @override
  String overviewFirstSlos(int count) {
    return '$count hata payı bitmek üzere';
  }

  @override
  String get overviewChangesTitle1h => 'Son 1 saatte ne değişti';

  @override
  String get overviewChangesTitle24h => 'Son 24 saatte ne değişti';

  @override
  String get overviewChangesTitle7d => 'Son 7 günde ne değişti';

  @override
  String overviewChangesDeployment(String name, String version) {
    return '$name $version yayına alındı';
  }

  @override
  String overviewChangesRollback(String name, String version) {
    return '$name $version sürümüne geri döndü';
  }

  @override
  String overviewChangesFrom(String version) {
    return 'önceki sürüm $version';
  }

  @override
  String overviewChangesOpenlog(String version) {
    return 'openlog $version sürümüne güncellendi';
  }

  @override
  String overviewChangesAgents(String version) {
    return 'Agent\'lar $version sürümüne güncellendi';
  }

  @override
  String overviewChangesAgentCount(int count) {
    return '$count sunucu';
  }

  @override
  String overviewChangesHostNew(String name) {
    return 'Yeni sunucu: $name';
  }

  @override
  String overviewChangesHostGone(String name) {
    return 'Sunucu artık yok: $name';
  }

  @override
  String get overviewChangesHostGoneHint => 'o zamandan beri veri göndermedi';

  @override
  String overviewChangesIncident(String name) {
    return 'Olay kapandı: $name';
  }

  @override
  String overviewChangesLasted(String time) {
    return '$time sürdü';
  }

  @override
  String overviewChangesHosts(int count) {
    return '$count sunucu';
  }

  @override
  String overviewChangesInventoryPackageAdded(int count) {
    return '$count paket kuruldu';
  }

  @override
  String overviewChangesInventoryPackageRemoved(int count) {
    return '$count paket kaldırıldı';
  }

  @override
  String overviewChangesInventoryPackageChanged(int count) {
    return '$count paket güncellendi';
  }

  @override
  String overviewChangesInventoryContainerAdded(int count) {
    return '$count yeni container';
  }

  @override
  String overviewChangesInventoryContainerRemoved(int count) {
    return '$count container kalktı';
  }

  @override
  String overviewChangesInventoryContainerChanged(int count) {
    return '$count container değişti';
  }

  @override
  String overviewChangesInventoryServiceAdded(int count) {
    return '$count yeni sistem servisi';
  }

  @override
  String overviewChangesInventoryServiceRemoved(int count) {
    return '$count sistem servisi kalktı';
  }

  @override
  String overviewChangesInventoryServiceChanged(int count) {
    return '$count sistem servisinin ayarı değişti';
  }

  @override
  String overviewChangesInventoryUserAdded(int count) {
    return '$count yeni kullanıcı';
  }

  @override
  String overviewChangesInventoryUserRemoved(int count) {
    return '$count kullanıcı silindi';
  }

  @override
  String overviewChangesInventoryUserChanged(int count) {
    return '$count kullanıcı değişti';
  }

  @override
  String overviewChangesInventoryListeningPortAdded(int count) {
    return '$count port açıldı';
  }

  @override
  String overviewChangesInventoryListeningPortRemoved(int count) {
    return '$count port kapandı';
  }

  @override
  String overviewChangesInventoryListeningPortChanged(int count) {
    return '$count portu başka bir program kullanıyor';
  }

  @override
  String overviewChangesInventoryOtherAdded(int count) {
    return '$count sistem ayarı eklendi';
  }

  @override
  String overviewChangesInventoryOtherRemoved(int count) {
    return '$count sistem ayarı kalktı';
  }

  @override
  String overviewChangesInventoryOtherChanged(int count) {
    return '$count sistem ayarı değişti';
  }

  @override
  String get overviewAnomaliesTitle => 'Ani değişimler';

  @override
  String get overviewAnomaliesAll => 'Hepsi';

  @override
  String get overviewAnomaliesHint => 'bu saatte olağan olana göre';

  @override
  String overviewAnomaliesNone(int count) {
    return 'Olağan dışı bir şey yok. $count değer izleniyor.';
  }

  @override
  String overviewAnomaliesLearning(String time) {
    return 'openlog neyin normal olduğunu hâlâ öğreniyor; en geç $time tarihinde biter.';
  }

  @override
  String overviewAnomaliesLearningSome(int count, String time) {
    return '$count değer daha öğreniliyor; en geç $time tarihinde biter.';
  }

  @override
  String overviewAnomaliesUp(String ratio) {
    return '$ratio katı';
  }

  @override
  String overviewAnomaliesDown(String share) {
    return '$share düştü';
  }

  @override
  String get overviewAnomaliesOver => 'Normale döndü';

  @override
  String overviewAnomaliesNow(String value, String low, String high) {
    return 'Şu an $value, bu saatte normali $low – $high.';
  }

  @override
  String overviewAnomaliesEnded(String value, String low, String high) {
    return 'Ölçülen $value, normali $low – $high.';
  }

  @override
  String get overviewAnomaliesNormal => 'normal aralık';

  @override
  String get overviewAnomaliesValue => 'ölçülen';

  @override
  String get overviewAnomaliesSignalsResponseTime => 'cevap süresi';

  @override
  String get overviewAnomaliesSignalsRequests => 'istek sayısı';

  @override
  String get overviewAnomaliesSignalsErrorRate => 'hata oranı';

  @override
  String get overviewAnomaliesSignalsVisitors => 'ziyaretçi';

  @override
  String get overviewAnomaliesSignalsPageViews => 'sayfa görüntüleme';

  @override
  String get overviewAnomaliesSignalsPageLoad => 'sayfa açılış süresi';

  @override
  String get overviewAnomaliesSignalsBrowserErrors => 'tarayıcı hataları';

  @override
  String get overviewAnomaliesSignalsCpu => 'CPU';

  @override
  String get overviewAnomaliesSignalsMemory => 'bellek';

  @override
  String get overviewAnomaliesSignalsDisk => 'disk kullanımı';

  @override
  String get overviewAnomaliesSignalsNetworkIn => 'gelen trafik';

  @override
  String get overviewAnomaliesSignalsNetworkOut => 'giden trafik';

  @override
  String get overviewAnomaliesSignalsLogLines => 'log satırı';

  @override
  String get overviewAnomaliesSignalsLogErrors => 'hata satırı';

  @override
  String overviewAnomaliesPerMinute(String value) {
    return 'dakikada $value';
  }

  @override
  String get overviewMachinesTitle => 'Makineler';

  @override
  String overviewMachinesLink(int count) {
    return '$count sunucu';
  }

  @override
  String get overviewMachinesRunning => 'çalışıyor';

  @override
  String get overviewMachinesSilent => 'sessiz';

  @override
  String get overviewMachinesContainers => 'container';

  @override
  String get overviewMachinesEmpty => 'Henüz veri gönderen bir sunucu yok.';

  @override
  String get overviewMachinesStart => 'İlk sunucuyu ekle';

  @override
  String get overviewMachinesCpu => 'CPU';

  @override
  String get overviewMachinesMemory => 'Bellek';

  @override
  String get overviewMachinesDisk => 'En dolu disk';

  @override
  String get overviewMachinesNetwork => 'Ağ';

  @override
  String overviewMachinesBusiest(String name, String value) {
    return '$name $value';
  }

  @override
  String overviewMachinesRest(int count) {
    return 'diğer $count sunucu';
  }

  @override
  String get overviewMachinesDisks => 'En dolu diskler';

  @override
  String overviewMachinesFullIn(String time) {
    return '$time sonra dolar';
  }

  @override
  String get overviewApplicationsTitle => 'Uygulamalar';

  @override
  String overviewApplicationsLink(int count) {
    return '$count servis';
  }

  @override
  String get overviewApplicationsEmpty =>
      'Henüz trace gönderen bir uygulama yok.';

  @override
  String get overviewApplicationsStart => 'Uygulama bağla';

  @override
  String get overviewApplicationsRequests => 'Dakikadaki istek';

  @override
  String get overviewApplicationsErrorRate => 'Hata oranı';

  @override
  String get overviewApplicationsP95 => 'Cevap süresi (p95)';

  @override
  String get overviewApplicationsVisits => 'Ziyaret';

  @override
  String get overviewApplicationsBefore1h => 'önceki saat';

  @override
  String get overviewApplicationsBefore24h => 'önceki gün';

  @override
  String get overviewApplicationsBefore7d => 'önceki hafta';

  @override
  String get overviewApplicationsBeforeTo1h => 'önceki saate';

  @override
  String get overviewApplicationsBeforeTo24h => 'önceki güne';

  @override
  String get overviewApplicationsBeforeTo7d => 'önceki haftaya';

  @override
  String get overviewApplicationsCurrent => 'bu dönem';

  @override
  String overviewApplicationsMore(String share, String beforeTo) {
    return '$beforeTo göre $share fazla';
  }

  @override
  String overviewApplicationsLess(String share, String beforeTo) {
    return '$beforeTo göre $share az';
  }

  @override
  String overviewApplicationsSame(String before) {
    return '$before ile aynı';
  }

  @override
  String get overviewApplicationsSlowest => 'En yavaş servisler';

  @override
  String get overviewApplicationsFailing => 'En çok hata veren servisler';

  @override
  String get overviewApplicationsNoFailing => 'Hiçbir servis hata vermedi.';

  @override
  String overviewApplicationsNewErrors(int count) {
    return '$count yeni hata';
  }

  @override
  String get overviewApplicationsNoNewErrors => 'Yeni hata yok';

  @override
  String get overviewSecurityTitle => 'Güvenlik';

  @override
  String get overviewSecurityLink => 'Bulgular';

  @override
  String get overviewSecurityCritical => 'kritik';

  @override
  String get overviewSecurityHigh => 'yüksek';

  @override
  String overviewSecurityAttacks(int count) {
    return 'süren saldırı';
  }

  @override
  String get overviewSecurityOverdue => 'süresi geçen';

  @override
  String get overviewSecurityDueSoon => 'bugün dolan';

  @override
  String get overviewSecurityEmpty =>
      'Henüz hiçbir sunucuda güvenlik sensörü yok.';

  @override
  String get overviewSecurityStart => 'Nasıl kurulur?';

  @override
  String get overviewSecurityTrend => 'Bulgular, son 30 gün';

  @override
  String get overviewSecurityOpened => 'açılan';

  @override
  String get overviewSecurityFixed => 'düzeltilen';

  @override
  String overviewSecurityCovered(String watched, int count) {
    return '$count Linux sunucusundan $watched tanesi izleniyor';
  }

  @override
  String overviewSecuritySilent(String names, int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count sensör sessiz: $names',
      one: '$names sunucusunun sensörü sessiz',
    );
    return '$_temp0';
  }

  @override
  String get overviewChecksTitle => 'Kontroller';

  @override
  String get overviewChecksEmpty =>
      'Henüz kontrol, zamanlanmış iş ya da SLO kurulmadı.';

  @override
  String get overviewChecksStart => 'Sitenize bir kontrol ekleyin';

  @override
  String get overviewChecksSynthetics => 'Site kontrolleri';

  @override
  String get overviewChecksJobs => 'Zamanlanmış işler';

  @override
  String get overviewChecksSlos => 'Hedefler (SLO)';

  @override
  String get overviewChecksBackup => 'openlog\'un kendi yedeği';

  @override
  String overviewChecksAllGood(int count) {
    return '$count tanesi de iyi';
  }

  @override
  String overviewChecksFailing(String failing, int count) {
    return '$count taneden $failing tanesi başarısız';
  }

  @override
  String overviewChecksHistory(
    String name,
    String uptime,
    String failed,
    int count,
  ) {
    return '$name: $uptime ayakta, aralığın $count parçasından $failed tanesinde hata var';
  }

  @override
  String get overviewChecksStatusOk => 'zamanında';

  @override
  String get overviewChecksStatusFailed => 'başarısız';

  @override
  String get overviewChecksStatusLate => 'haber vermedi';

  @override
  String get overviewChecksStatusWaiting => 'henüz çalışmadı';

  @override
  String overviewChecksUsed(String used) {
    return 'hata payının $used kadarı kullanıldı';
  }

  @override
  String get overviewChecksNoRequests => 'henüz istek yok';

  @override
  String overviewChecksBackupAt(String time) {
    return 'sonuncusu $time önce';
  }

  @override
  String get overviewChecksBackupNever => 'henüz yok';

  @override
  String overviewChecksTested(String time) {
    return 'geri yükleme $time önce denendi';
  }

  @override
  String get overviewChecksUntested => 'geri yükleme hiç denenmedi';

  @override
  String get overviewChecksBudget => 'kullanılan hata payı';

  @override
  String get overviewChecksProblemLate => 'gecikti';

  @override
  String get overviewChecksProblemRestoreTest =>
      'geri yükleme denemesi başarısız';

  @override
  String get overviewNewTitle => 'İlk sunucunuzu ekleyin';

  @override
  String get overviewNewText =>
      'Tek komut agent\'ı kurar. Makine, diskleri, container\'ları ve logları bir dakika sonra burada olur.';

  @override
  String get overviewNewButton => 'Sunucu ekle';

  @override
  String get overviewNewOther =>
      'Ya da bir uygulama, web sitesi veya veritabanıyla başlayın';

  @override
  String get overviewEditButton => 'Düzenle';

  @override
  String get overviewEditTitle => 'Bu sayfayı düzenle';

  @override
  String get overviewEditHint =>
      'Bir bölümü sürükleyin ya da oklarla taşıyın. Bu düzen yalnızca sizin için geçerlidir, web\'de de telefonda da.';

  @override
  String get overviewEditSectionsFirst => 'Önce bunlar';

  @override
  String get overviewEditSectionsChanges => 'Ne değişti';

  @override
  String get overviewEditSectionsAnomalies => 'Ani değişimler';

  @override
  String get overviewEditSectionsMachines => 'Makineler';

  @override
  String get overviewEditSectionsApplications => 'Uygulamalar';

  @override
  String get overviewEditSectionsSecurity => 'Güvenlik';

  @override
  String get overviewEditSectionsChecks => 'Kontroller';

  @override
  String overviewEditUp(String name) {
    return '$name bölümünü yukarı al';
  }

  @override
  String overviewEditDown(String name) {
    return '$name bölümünü aşağı al';
  }

  @override
  String overviewEditShow(String name) {
    return '$name bölümünü göster';
  }

  @override
  String get overviewEditReset => 'Olağan sıra';

  @override
  String get overviewEditSaveFailed => 'Değişikliğiniz kaydedilemedi.';

  @override
  String get navIncidents => 'Olaylar';

  @override
  String get serviceTabTransactions => 'Transaction\'lar';

  @override
  String get serviceTabDatabases => 'Veritabanları';

  @override
  String get transactionsEmpty => 'Bu aralıkta transaction yok.';

  @override
  String get serviceDatabasesEmpty => 'Bu aralıkta veritabanı sorgusu yok.';

  @override
  String transactionsShare(String percent) {
    return 'sürenin %$percent\'i';
  }

  @override
  String get sortTimeConsumed => 'Harcanan süre';

  @override
  String get sortThroughput => 'Hacim';

  @override
  String get sortCalls => 'Çağrı';

  @override
  String get sortSlowest => 'En yavaş';

  @override
  String get sortErrors => 'Hata';

  @override
  String get deploymentsTitle => 'Deploy\'lar';

  @override
  String get deploymentsEmpty => 'Bu aralıkta sürüm değişikliği yok.';

  @override
  String get deploymentsRollback => 'geri alma';

  @override
  String get deploymentsFirst => 'ilk sürüm';

  @override
  String deploymentsWindow(int minutes) {
    return 'Öncesi ve sonrası $minutes dakika';
  }

  @override
  String deploymentsNewErrors(int count) {
    return 'Bu deploy\'dan sonra ilk kez görülen $count hata grubu';
  }

  @override
  String get serviceLatencyChart => 'Gecikme (p95)';

  @override
  String get serviceApdexChart => 'Apdex';

  @override
  String get serviceTopTransactions =>
      'Harcanan süreye göre en üst transaction\'lar';

  @override
  String get serviceAllTransactions => 'Tüm transaction\'lar';

  @override
  String get serviceHosts => 'Sunucular';

  @override
  String get serviceContainers => 'Container\'lar';

  @override
  String get servicePods => 'Pod\'lar';

  @override
  String get apdexTitle => 'Apdex eşiği';

  @override
  String get apdexExplain =>
      'Bu süreye kadar süren istekler memnun sayılır; dört katına kadar olanlar yarı memnun.';

  @override
  String get apdexThreshold => 'Milisaniye';

  @override
  String apdexDefault(int ms) {
    return 'Apdex $ms ms (varsayılan)';
  }

  @override
  String apdexSet(int ms) {
    return 'Apdex $ms ms';
  }

  @override
  String get apdexUnavailable => 'Bu kurulumda servis ayarı saklanamıyor.';

  @override
  String get serviceUnknownHost =>
      'Bunun agent verisi yok; açılacak bir sayfası yok.';

  @override
  String get errorsLastMessage => 'Son mesaj';

  @override
  String get errorsStacktrace => 'Yığın izi';

  @override
  String get errorsNoStack => 'Bu grup için yığın izi yok.';

  @override
  String errorsSymbolicated(int count) {
    return '$count çerçeve source map ile çözüldü.';
  }

  @override
  String get errorsAffected => 'Etkilenenler';

  @override
  String get errorsAffectedVersions => 'Sürümler';

  @override
  String get errorsAffectedHosts => 'Sunucular';

  @override
  String get errorsAffectedContainers => 'Container\'lar';

  @override
  String get errorsAffectedTransactions => 'Transaction\'lar';

  @override
  String get errorsSamples => 'Örnek istekler';

  @override
  String get errorsNoSamples => 'Saklanmış örnek istek yok.';

  @override
  String get errorsActivity => 'Geçmiş';

  @override
  String get hostApmServices => 'İz gönderen servisler';

  @override
  String get settingsProfile => 'Profil';

  @override
  String get settingsSecurity => 'Güvenlik';

  @override
  String get profileLanguage => 'Dil';

  @override
  String get profileLanguageHint =>
      'Bu uygulamanın, web konsolunun ve size giden e-postaların dili. Otomatik: organizasyonun dili, o seçilmemişse telefonun dili.';

  @override
  String get profileLanguageAuto => 'Otomatik';

  @override
  String get securityPassword => 'Parola';

  @override
  String get securityPasswordHint =>
      'Parolayı değiştirmek diğer oturumlarınızı kapatır; bu cihaz açık kalır.';

  @override
  String get securityCurrentPassword => 'Şimdiki parola';

  @override
  String get securityNewPassword => 'Yeni parola';

  @override
  String get securityConfirmPassword => 'Yeni parolayı tekrarlayın';

  @override
  String get securityMismatch => 'Yeni parolalar eşleşmiyor.';

  @override
  String securityMinLength(int count) {
    return 'En az $count karakter.';
  }

  @override
  String get securityChangePassword => 'Parolayı değiştir';

  @override
  String get securityPasswordChanged =>
      'Parola değişti; diğer oturumlar kapatıldı.';

  @override
  String get settingsMembers => 'Üyeler';

  @override
  String get membersTitle => 'Üyeler';

  @override
  String get membersRole => 'Rol';

  @override
  String get membersYou => 'siz';

  @override
  String membersJoined(String when) {
    return 'katıldı $when';
  }

  @override
  String membersKeysRevoked(String keys) {
    return 'İptal edilen API anahtarları (yeni rol bunlara sahip olamaz): $keys';
  }

  @override
  String get membersRemove => 'Çıkar';

  @override
  String get membersRemoveTitle => 'Üye çıkarılsın mı?';

  @override
  String membersRemoveBody(String email) {
    return '$email bu organizasyona erişemez olacak.';
  }

  @override
  String get membersLeave => 'Ayrıl';

  @override
  String get membersLeaveTitle => 'Organizasyondan ayrılınsın mı?';

  @override
  String membersLeaveBody(String org) {
    return '$org erişiminiz kalkar; geri dönmek için yeni bir davet gerekir.';
  }

  @override
  String get membersForbidden => 'Rolünüz üyeleri yönetmeye yetmiyor.';

  @override
  String get invitationsTitle => 'Davetler';

  @override
  String get invitationsEmpty => 'Bekleyen davet yok.';

  @override
  String get invitationsNew => 'Yeni davet';

  @override
  String get invitationsEmail => 'E-posta';

  @override
  String get invitationsSend => 'Davet gönder';

  @override
  String get invitationsResend => 'Yenile';

  @override
  String get invitationsRevoke => 'Daveti iptal et';

  @override
  String get invitationsExpired => 'süresi doldu';

  @override
  String invitationsExpires(String when) {
    return 'biter $when';
  }

  @override
  String invitationsSentTo(String email) {
    return '$email adresine davet e-postası gönderildi.';
  }

  @override
  String invitationsNotSent(String email) {
    return '$email için davet oluşturuldu ama e-posta gönderilemedi; bağlantıyı kendiniz iletin.';
  }

  @override
  String get invitationsDone => 'Tamam';

  @override
  String get inviteAlreadyMember => 'Bu organizasyonun zaten üyesisiniz.';

  @override
  String get inviteConfirmLabel => 'Parolayı tekrarlayın';

  @override
  String inviteDescription(String email, String role) {
    return '$email adresi $role rolüyle davet edildi.';
  }

  @override
  String get inviteExistingUser =>
      'Zaten bir hesabınız var. Daveti kabul etmek için parolanızı girin.';

  @override
  String get inviteInvalid =>
      'Bu davet bağlantısı geçersiz, kullanılmış ya da süresi dolmuş.';

  @override
  String get inviteMismatch => 'Parolalar eşleşmiyor.';

  @override
  String get inviteNameLabel => 'Adınız';

  @override
  String get inviteNewUser => 'Hesabınızı oluşturmak için bir parola seçin.';

  @override
  String get invitePasswordLabel => 'Parola';

  @override
  String get inviteSubmit => 'Daveti kabul et';

  @override
  String inviteTitle(String org) {
    return '$org organizasyonuna katıl';
  }

  @override
  String get inviteWrongPassword => 'Parola hatalı.';

  @override
  String get mailLinkContinue => 'Devam et';

  @override
  String get mailLinkHint =>
      'Davet ya da doğrulama e-postasındaki bağlantıyı yapıştırın. E-posta uygulamasında bağlantıya basılı tutarak kopyalayabilirsiniz.';

  @override
  String get mailLinkLabel => 'Bağlantı ya da kod';

  @override
  String get mailLinkNeedsServer =>
      'Kod tek başına hangi sunucudan geldiğini söylemez. Bağlantının tamamını yapıştırın.';

  @override
  String get mailLinkOpen => 'E-postayla gelen bir bağlantım var';

  @override
  String mailLinkOtherServer(String server) {
    return 'Bu bağlantı $server sunucusundan. Önce buradan çıkış yapın.';
  }

  @override
  String get mailLinkTitle => 'E-postadaki bağlantı';

  @override
  String get mailLinkUnknown =>
      'Bu, bir openlog daveti ya da doğrulama bağlantısı değil.';

  @override
  String get verifyEmailInvalid =>
      'Bu doğrulama bağlantısı geçersiz, kullanılmış ya da süresi dolmuş. Giriş yapıp yenisini isteyin.';

  @override
  String get verifyEmailSuccess => 'E-posta adresiniz doğrulandı.';

  @override
  String invitationsExpiredAt(String when) {
    return 'bitti $when';
  }

  @override
  String invitationsBy(String email) {
    return 'davet eden $email';
  }

  @override
  String invitationsSentAt(String when) {
    return 'e-posta $when gönderildi';
  }

  @override
  String get invitationsNotMailed => 'e-posta gönderilmedi';

  @override
  String invitationsRevokeBody(String email) {
    return '$email adresine giden bağlantı artık çalışmaz.';
  }

  @override
  String get invitationsDescription =>
      'Davetler henüz e-postayla gönderilmiyor: bağlantıyı davet ettiğiniz kişiye iletin. Bağlantı 7 gün sonra geçersiz olur.';

  @override
  String get invitationsDescriptionEmail =>
      'Davet edilen kişiye katılma bağlantısı içeren bir e-posta gönderilir. Bağlantılar 7 gün sonra geçersiz olur; yenilemek için yeniden gönderin.';

  @override
  String get invitationsLinkNote =>
      'Bu bağlantıya sahip herkes süresi dolana kadar davet edilen rolle katılabilir. Yalnızca bir kez gösterilir.';

  @override
  String get settingsLicenseKeys => 'Lisans anahtarları';

  @override
  String get settingsApiKeys => 'API anahtarları';

  @override
  String get settingsBrowserKeys => 'Tarayıcı anahtarları';

  @override
  String get keysName => 'Ad';

  @override
  String get keysCreate => 'Oluştur';

  @override
  String get keysSave => 'Kaydet';

  @override
  String keysCreated(String name) {
    return '$name oluşturuldu.';
  }

  @override
  String get keysShownOnce => 'Bu değer yalnızca bir kez gösterilir.';

  @override
  String get keysImported =>
      'Değer dışarıdan verildiği için gösterilecek bir şey yok.';

  @override
  String get keysRevoke => 'İptal et';

  @override
  String get keysRevoked => 'iptal edildi';

  @override
  String keysRevokeTitle(String name) {
    return '$name iptal edilsin mi?';
  }

  @override
  String keysLastUsed(String when) {
    return 'son kullanım $when';
  }

  @override
  String get keysNeverUsed => 'hiç kullanılmadı';

  @override
  String keysExpires(String when) {
    return 'biter $when';
  }

  @override
  String get keysExpired => 'süresi doldu';

  @override
  String keysCreatedBy(String email) {
    return 'oluşturan $email';
  }

  @override
  String get keysForbidden => 'Rolünüz bu anahtarları yönetmeye yetmiyor.';

  @override
  String get licenseKeysEmpty => 'Lisans anahtarı yok.';

  @override
  String get licenseKeysNew => 'Yeni lisans anahtarı';

  @override
  String get licenseKeysRevokeBody =>
      'Bu anahtarla veri gönderen agent\'lar durur. Sunucu, yetki önbelleği dolana kadar kısa bir süre kabul etmeye devam edebilir.';

  @override
  String get licenseKeysUseOwn => 'Kendi anahtar değerimi kullan';

  @override
  String get licenseKeysValue => 'Anahtar değeri';

  @override
  String get licenseKeysValueHelp =>
      'Başka bir backend\'den gelen mevcut bir anahtarı korumak için kullanın; değer yalnızca hash olarak saklanır ve tekrar gösterilemez.';

  @override
  String get licenseKeysValueChars =>
      'Yalnızca yazdırılabilir ASCII karakterler kullanın — boşluk, tırnak veya ters eğik çizgi olmadan.';

  @override
  String licenseKeysValueLength(String min, String max, String count) {
    return '$min–$max karakter olmalı (şu an $count).';
  }

  @override
  String get licenseKeysCustom => 'özel';

  @override
  String get licenseKeysUsage =>
      'openlog-license-key başlığıyla (ya da Authorization: Bearer) gönderin. Yalnızca bir kez gösterilir.';

  @override
  String get apiKeysEmpty => 'API anahtarı yok.';

  @override
  String get apiKeysNew => 'Yeni API anahtarı';

  @override
  String get apiKeysViewerOnly =>
      'Yazma yetkisi olan anahtarı yalnızca yöneticiler oluşturabilir.';

  @override
  String get apiKeysRevokeBody =>
      'Bu anahtarı kullanan betikler hemen çalışmaz olur.';

  @override
  String get apiKeysExpiry => 'Bitiş';

  @override
  String get apiKeysExpiryOptionsNever => 'Süresiz';

  @override
  String get apiKeysExpiryOptionsD30 => '30 gün sonra';

  @override
  String get apiKeysExpiryOptionsD90 => '90 gün sonra';

  @override
  String get apiKeysExpiryOptionsD365 => '1 yıl sonra';

  @override
  String get apiKeysUsageRead =>
      'Authorization: Bearer <anahtar> olarak gönderin. Yalnızca veri okuyabilir ve yalnızca bir kez gösterilir.';

  @override
  String get apiKeysUsageWriting =>
      'Authorization: Bearer <anahtar> olarak gönderin. Veri okuyabilir ve yapılandırmayı değiştirebilir; yalnızca bir kez gösterilir.';

  @override
  String get apiKeysUsageFindings =>
      'Authorization: Bearer <anahtar> olarak gönderin. Yalnızca tarayıcı sonuçlarını gönderebilir, hiçbir şey okuyamaz; yalnızca bir kez gösterilir.';

  @override
  String get apiKeysUsageScanner =>
      'openlog-scanner için OPENLOG_SCANNER_API_KEY olarak tanımlayın. Yalnızca sırası gelen taramayı alıp sonucunu gönderebilir; yalnızca bir kez gösterilir.';

  @override
  String get apiKeysUsageSecurityReader =>
      'Authorization: Bearer <anahtar> olarak gönderin ya da openlog-mcp için OPENLOG_MCP_API_KEY olarak tanımlayın. Viewer\'ın okuduklarını ve güvenlik bulgularını okur, hiçbir şeyi değiştirmez; yalnızca bir kez gösterilir.';

  @override
  String get apiKeysUsageBuilds =>
      'CI\'ınızdan Authorization: Bearer <anahtar> olarak gönderin. Yalnızca ne üretildiğini bildirebilir, hiçbir şey okuyamaz; yalnızca bir kez gösterilir.';

  @override
  String get browserKeysEmpty => 'Tarayıcı anahtarı yok.';

  @override
  String get browserKeysNew => 'Yeni tarayıcı anahtarı';

  @override
  String get browserKeysService => 'Servis adı';

  @override
  String get browserKeysKindBrowser => 'Tarayıcı';

  @override
  String get browserKeysKindMobile => 'Mobil';

  @override
  String get browserKeysOriginsLabel => 'İzinli adresler';

  @override
  String get browserKeysAppIds => 'İzinli uygulama kimlikleri';

  @override
  String get browserKeysRevokeBody =>
      'Bu anahtarla veri gönderen sayfalar ve uygulamalar durur.';

  @override
  String get browserKeysEnvironment => 'Ortam';

  @override
  String get browserKeysRateLimit => 'Olay/dk';

  @override
  String browserKeysRateLimitHelp(String min, String max) {
    return 'Dakikada $min ile $max olay arasında olmalı.';
  }

  @override
  String get browserKeysSampleRate => 'Örnekleme';

  @override
  String get browserKeysSampleRateHelp =>
      '0\'dan büyük, en fazla 1 olmalı (1 = her olay gönderilir).';

  @override
  String get browserKeysAnalyticsMode => 'Analitik';

  @override
  String get browserKeysAnalyticsModesOff => 'Kapalı';

  @override
  String get browserKeysAnalyticsModesSessions => 'Oturumlar';

  @override
  String get browserKeysAnalyticsModesVisitors => 'Ziyaretçiler';

  @override
  String get browserKeysAnalyticsModeHelp =>
      'Ziyaretçiler seçeneği DAU, MAU ve elde tutma için her cihazda kalıcı bir kimlik tutar; bu, ziyaretçilerinizin onayını gerektirebilir.';

  @override
  String get browserKeysKindHelp =>
      'Tarayıcı anahtarını kökenler sınırlar; kökeni tarayıcı belirler ve sayfa onu taklit edemez. Mobil uygulamanın kökeni yoktur, bunun yerine kendi uygulama kimliğini bildirir — bu daha zayıf bir denetimdir, çünkü herhangi bir şey herhangi bir kimliği iddia edebilir.';

  @override
  String get browserKeysOriginsHelp =>
      'Tam kökenler ya da alt alan adı joker\'leri, virgülle ayrılır. Boş liste reddedilir: boş bir alan güvensiz ayar olmamalı.';

  @override
  String get browserKeysAppIdsHelp =>
      'Android paket adları ve iOS paket kimlikleri, virgülle ayrılır. Bu liste kopyalanmış bir anahtarın gelişigüzel kullanımını daraltır; bir programın sizin uygulama kimliğinizi iddia etmesini engellemez.';

  @override
  String get browserKeysEditTitle => 'Anahtarı değiştir';

  @override
  String get browserKeysEditDescription =>
      'Kökenler, örnekleme ve hız sınırı bir sonraki önbellek yenilemesinde, siteye dokunmadan geçerli olur.';

  @override
  String get browserKeysEdit => 'Düzenle';

  @override
  String get browserKeysUsage =>
      'Bu değeri sayfadaki ya da uygulamadaki SDK\'ya verin. Kaybolan anahtarın yerine yenisi oluşturulur.';

  @override
  String get settingsSourceMaps => 'Source map\'ler';

  @override
  String get settingsAuditLog => 'Denetim kaydı';

  @override
  String get sourceMapsDescription =>
      'Source map, küçültülmüş tarayıcı stack\'ini kendi dosyalarınıza geri çevirir: hata at n (main.3f2a1b9c.js:1:842) yerine at greet (src/app.ts:5:3) diye okunur. Eşleştirme dosya adıyla yapılır, dolayısıyla her dağıtım kendi yeni paketlerinin map\'lerini yükler.';

  @override
  String get sourceMapsApplication => 'Uygulama';

  @override
  String get sourceMapsUpload => 'Yükle';

  @override
  String get sourceMapsHint =>
      'Derlemenizin ürettiği .map dosyasını seçin; ait olduğu script adı altında saklanır.';

  @override
  String sourceMapsWillStoreAs(String script) {
    return '$script için saklanacak';
  }

  @override
  String sourceMapsTooLarge(String size) {
    return 'Dosya $size sınırından büyük.';
  }

  @override
  String get sourceMapsEmptyHint =>
      'Paketlerin map\'leri buraya yüklenene kadar tarayıcı stack\'leri küçültülmüş kalır.';

  @override
  String get sourceMapsNote =>
      'Aynı script\'i yeniden yüklemek mevcut map\'in yerine geçer. Map\'ler geri sunulmaz; yalnızca stack\'i çözmek için okunur.';

  @override
  String get sourceMapsNoFile => 'Dosya seçilmedi';

  @override
  String get sourceMapsPick => 'Dosya seç';

  @override
  String sourceMapsBy(String who) {
    return 'yükleyen: $who';
  }

  @override
  String get sourceMapsEmpty => 'Kayıtlı source map yok.';

  @override
  String sourceMapsSize(String kb) {
    return '$kb KB';
  }

  @override
  String get sourceMapsDeleteBody =>
      'Bu dosyanın ait olduğu sürümün tarayıcı yığınları bir daha çözülmez.';

  @override
  String get auditActor => 'Kim';

  @override
  String get auditAction => 'İşlem';

  @override
  String get auditActionHint => 'Önek: member. ya da member.remove';

  @override
  String get auditEmpty => 'Bu süzgeçle kayıt yok.';

  @override
  String get auditMore => 'Daha eskiler';

  @override
  String get auditEnd => 'Kaydın sonu.';

  @override
  String get auditUnknownActor => 'bilinmiyor';

  @override
  String get auditWithKey => 'API anahtarıyla';

  @override
  String get auditForbidden => 'Rolünüz denetim kaydını okumaya yetmiyor.';

  @override
  String get settingsOrganization => 'Organizasyon';

  @override
  String get orgName => 'Ad';

  @override
  String get orgRename => 'Adı değiştir';

  @override
  String get orgCreated => 'Oluşturuldu';

  @override
  String get orgTenantId => 'Tenant kimliği';

  @override
  String get orgId => 'Organizasyon kimliği';

  @override
  String get orgLanguage => 'Organizasyon dili';

  @override
  String get orgLanguageHint =>
      'Kendi dilini seçmemiş kişiler için: onlara giden e-postalar ve telefonlarındaki bu uygulama.';

  @override
  String get orgLanguageNone => 'Seçilmedi';

  @override
  String get orgForbidden => 'Rolünüz organizasyonu değiştirmeye yetmiyor.';

  @override
  String get settingsSampling => 'APM örnekleme';

  @override
  String get settingsUsage => 'Kullanım ve plan';

  @override
  String get usagePeriod => 'Dönem';

  @override
  String get usageCurrent => 'Bu dönem';

  @override
  String get usagePrevious => 'Önceki dönem';

  @override
  String get usageSaas => 'SaaS';

  @override
  String get usageSelfHosted => 'Kendi sunucunuzda';

  @override
  String get usagePlanDefault => 'Plan atanmadı; katalog varsayılanı geçerli.';

  @override
  String get usageBlocked => 'Veri alımı durduruldu: plan sınırı aşıldı.';

  @override
  String get usageIngest => 'Alınan veri';

  @override
  String get usageHosts => 'Sunucular';

  @override
  String get usageUsers => 'Kullanıcılar';

  @override
  String get usageContainers => 'Container\'lar';

  @override
  String get usageServices => 'Servisler';

  @override
  String get usageQueries => 'Sorgular';

  @override
  String get usageStored => 'Saklanan (sıkıştırılmış)';

  @override
  String get usageUnlimited => 'Sınırsız';

  @override
  String usageProjected(String value) {
    return 'Dönem sonu tahmini: $value';
  }

  @override
  String usageProjectedPercent(String value, int percent) {
    return 'Dönem sonu tahmini: $value (sınırın %$percent\'i)';
  }

  @override
  String get usageBySignal => 'Sinyale göre';

  @override
  String get usageRetention => 'Saklama';

  @override
  String usageDays(int count) {
    return '$count gün';
  }

  @override
  String get usageForbidden => 'Rolünüz kullanımı görmeye yetmiyor.';

  @override
  String get settingsStorage => 'Depolama';

  @override
  String get storageNotMeasured => 'Diskler henüz ölçülmedi.';

  @override
  String storageLevels(int warn, int high) {
    return 'Uyarı %$warn, yüksek %$high.';
  }

  @override
  String storageFree(String free, String total) {
    return '$free boş / $total';
  }

  @override
  String get installationHeartbeatOff =>
      'Heartbeat ayarlı değil: openlog durursa kimseye haber gitmez.';

  @override
  String get installationBackupOff => 'Günlük yedekler kapalı.';

  @override
  String get installationOnWeb => 'Bu ayarlar web\'de değiştirilir.';

  @override
  String srvFixed(String name) {
    return 'Sunucuda $name ile ayarlı ve uygulamadan önceliklidir. Değeri burada değiştirmek için oradan kaldırın.';
  }

  @override
  String get srvSaved =>
      'Kaydedildi. Bir dakika içinde, yeniden başlatma olmadan uygulanır.';

  @override
  String get srvSave => 'Kaydet';

  @override
  String get srvRemove => 'Kaldır';

  @override
  String get srvNoSecretsKey =>
      'Sunucuda OPENLOG_SECRETS_KEY ayarlı değil, bu yüzden gizli değerler saklanamaz.';

  @override
  String get srvHeartbeatTitle => 'Heartbeat';

  @override
  String get srvHeartbeatDescription =>
      'openlog çalıştığı ve veri yazdığı sürece dışarıdaki bir servisin adresine her dakika istek atar. İstekler kesilince o servis size haber verir. openlog durduğunu kendisi söyleyemez.';

  @override
  String get srvHeartbeatOn => 'Gönderiliyor';

  @override
  String get srvHeartbeatOff => 'Ayarlanmadı';

  @override
  String get srvHeartbeatFailing => 'Gönderilmiyor';

  @override
  String get srvHeartbeatLast => 'Son cevap:';

  @override
  String srvHeartbeatProblem(String reason) {
    return 'İstek atılmıyor, çünkü openlog çalışmıyor: $reason';
  }

  @override
  String get srvHeartbeatUrl => 'Adres';

  @override
  String get srvHeartbeatUrlHelp =>
      'healthchecks.io ya da benzeri bir serviste periyodu 1 dakika olan bir kontrol oluşturup ping adresini yapıştırın. Şifreli saklanır ve bir daha gösterilmez.';

  @override
  String get srvHeartbeatUrlReplace =>
      'Bir adres ayarlı ve bir daha gösterilmez. Değiştirmek için yenisini girin.';

  @override
  String get srvHeartbeatTest => 'Şimdi dene';

  @override
  String get srvHeartbeatTestOk => 'Servis cevap verdi.';

  @override
  String get srvHeartbeatTestHeldBack =>
      'openlog çalışmadığı için düzenli istekler şu anda atılmıyor.';

  @override
  String get srvSignupTitle => 'Kayıt olma';

  @override
  String get srvSignupDescription =>
      'Bu sunucuya ulaşan herkes hesap ve organizasyon oluşturabilir mi.';

  @override
  String get srvSignupOpen => 'Herkese açık';

  @override
  String get srvSignupClosed => 'Kapalı';

  @override
  String get srvSignupClose => 'Kaydı kapat';

  @override
  String get srvSignupReopen => 'Kaydı yeniden aç';

  @override
  String get srvSignupConfirmTitle => 'Kayıt herkese açılsın mı?';

  @override
  String get srvSignupConfirmBody =>
      'Bu sunucuya ulaşabilen herkes kendi hesabını ve organizasyonunu oluşturabilecek.';

  @override
  String get srvSignupConfirm => 'Kaydı aç';

  @override
  String get srvSignupNote =>
      'Kapatmak var olan hesap ve organizasyonlara dokunmaz. Davetler ve var olan bir organizasyona tek oturum açma çalışmaya devam eder; daha önce kayıt olmuş biri e-posta adresini yine doğrulayabilir.';

  @override
  String get srvSignupNotAllowed =>
      'Bu sunucu OPENLOG_SIGNUP_ENABLED=true ile çalışmıyor. Kayıt yalnızca orada açılabilir, çünkü o ayar sunucuyu kimin yönetebileceğini ve kontrollerin hangi ağlara ulaşabileceğini de belirler.';

  @override
  String get srvNoticesTitle =>
      'openlog\'un kendi sorunları kime haber verilir';

  @override
  String get srvNoticesDescription =>
      'Dolan disk, yazılamayan veri, eskiyen yedek: openlog sorun başlayınca bir, bitince bir mesaj gönderir. Birden fazla organizasyonu olan kurulumda yalnızca birine haber verilir.';

  @override
  String get srvNoticesHere => 'Bu organizasyona haber verilir.';

  @override
  String srvNoticesElsewhere(String name) {
    return '$name organizasyonuna haber verilir.';
  }

  @override
  String get srvNoticesNobody =>
      'Kimseye haber verilmiyor. Bu organizasyona haber verilmesi için formu kaydedin.';

  @override
  String get srvNoticesChannels => 'Kanallar';

  @override
  String get srvNoticesNone =>
      'Kanal seçilmezse yönlendirme kuralları karar verir; uyan kural yoksa mesaj bütün kanallara gider. PagerDuty ve Opsgenie o durumda yalnızca kritik olanları alır.';

  @override
  String get srvNoticesNoChannels =>
      'Bu organizasyonun henüz bildirim kanalı yok. Uyarılar, Kanallar altından ekleyin.';

  @override
  String get srvNoticesDisabled => 'Kapalı';

  @override
  String get srvNoticesTakeOver => 'Bunun yerine bu organizasyona haber ver';

  @override
  String get srvNoticesLevels =>
      'Diskin yüzde kaçtan itibaren bildirileceği Depolama sekmesinde ayarlanır.';

  @override
  String get srvBackupTitle => 'Yedekler';

  @override
  String get srvBackupDescription =>
      'PostgreSQL veritabanının günlük kopyası: kullanıcılar, organizasyonlar, anahtarlar, kurallar ve dashboard\'lar.';

  @override
  String get srvBackupLast => 'Son iyi yedek';

  @override
  String get srvBackupLastCopy => 'S3\'e son kopya';

  @override
  String get srvBackupOld => 'Son iyi yedek çok eski.';

  @override
  String get srvBackupUnavailable =>
      'Yedekleri openlog-updater alır ve burada çalışan yok. Kubernetes\'te PostgreSQL\'i operatörüyle ya da sağlayıcınızla yedekleyin.';

  @override
  String get srvBackupEnabled => 'Her gün yedek al';

  @override
  String get srvBackupAt => 'Saat (UTC)';

  @override
  String get srvBackupKeep => 'Saklama süresi (gün)';

  @override
  String get srvBackupCopy => 'Her yedeği S3 uyumlu depolamaya kopyala';

  @override
  String srvBackupCopyTo(String url) {
    return 'Her yedek $url adresine kopyalanır.';
  }

  @override
  String get srvBackupS3Url => 'Bucket adresi';

  @override
  String get srvBackupS3UrlHelp =>
      'Ön ekiyle birlikte, / ile bitmeli. openlog orada silme yapmaz: bucket\'a süre dolumu kuralı koyun.';

  @override
  String get srvBackupS3Region => 'Bölge';

  @override
  String get srvBackupS3Key => 'Erişim anahtarı';

  @override
  String get srvBackupS3KeyHelp => 'Boş: sunucunun kendi AWS rolü.';

  @override
  String get srvBackupS3Secret => 'Gizli anahtar';

  @override
  String get srvBackupS3SecretNeeded =>
      'Şifreli saklanır ve bir daha gösterilmez. Adres ya da erişim anahtarı değişince yeniden istenir.';

  @override
  String get srvBackupS3SecretKept =>
      'Bir gizli anahtar saklı. Değişmemesi için boş bırakın.';

  @override
  String get srvBackupLastTest => 'Son geri yükleme denemesi';

  @override
  String srvBackupTestResult(String tables, String rows, String seconds) {
    return '$tables tablo, $rows satır, $seconds sn';
  }

  @override
  String get srvBackupLastLogs => 'Güvenlik loglarının son kopyası';

  @override
  String get srvBackupTest =>
      'En yeni yedeği haftada bir deneme olarak geri yükle';

  @override
  String get srvBackupTestHelp =>
      'Çalışandan ayrı, sonra silinen bir veritabanına. Birkaç dakika için biraz boş disk alanı ve yarım işlemci ister.';

  @override
  String get srvBackupTestNow => 'Geri yüklemeyi şimdi dene';

  @override
  String get srvBackupLogs => 'Güvenlik loglarını da 15 dakikada bir kopyala';

  @override
  String get srvBackupLogsHelp =>
      'Girişler, sudo, hesaplar, cron, sensörün olayları, bulgular ve denetim kaydı. Sunucu yok edilirse öncesinde ne olduğunu bunlar gösterir.';

  @override
  String get srvBackupNotIn => 'Yedekte olmayanlar';

  @override
  String get srvBackupNotInTelemetry =>
      'Loglar, metrikler, trace\'ler ve sensörün olayları. Sunucu giderse onlar da gider; güvenlik loglarının kopyasındakiler dışında.';

  @override
  String get srvBackupEnvNotIn =>
      '.env dosyası, çünkü yedekler şifreli değil. .env içindeki OPENLOG_SECRETS_KEY olmadan kayıtlı parolalar okunamaz: bir kopyasını parola yöneticisinde tutun.';

  @override
  String get srvBackupNotInFiles =>
      'Sunucuya kendinizin koyduğu dosyalar, örneğin sertifikalar.';

  @override
  String get srvBackupEncryptionTitle => 'Şifreleme';

  @override
  String get srvBackupEncryptionOn => 'Şifreli';

  @override
  String get srvBackupEncryptionOff => 'Şifreli değil';

  @override
  String get srvBackupEncryptionDescription =>
      'Yedekler bir açık anahtarla şifrelenir. Onları yalnızca özel anahtar açar; onu sunucunun dışında siz saklarsınız. O olmadan yedeği kimse geri yükleyemez, siz de.';

  @override
  String get srvBackupEncryptionFromNext =>
      'Sonraki yedek şifrelenecek. Öncekiler süreleri dolana kadar olduğu gibi kalır.';

  @override
  String get srvBackupEncryptionMake => 'Anahtar oluştur';

  @override
  String get srvBackupEncryptionMakeAnother => 'Bir anahtar daha ekle';

  @override
  String get srvBackupEncryptionOwn => 'Kendi açık anahtarımı kullan';

  @override
  String get srvBackupEncryptionOwnLabel => 'Açık anahtar (age)';

  @override
  String get srvBackupEncryptionOwnHelp =>
      'age1 ile başlar. Örneğin age-keygen ile oluşturulur. Özel anahtarı buraya asla girmeyin.';

  @override
  String get srvBackupEncryptionKeep =>
      'Bunu şimdi parola yöneticisine koyun. Bir kez gösterilir ve sunucuda saklanmaz.';

  @override
  String get srvBackupEncryptionPaste =>
      'Özel anahtarı koyduğunuz yerden alıp girin';

  @override
  String get srvBackupEncryptionPasteHelp =>
      'Anahtarın sizde olduğunu gösterir. Bu telefonda karşılaştırılır, gönderilmez.';

  @override
  String get srvBackupEncryptionDifferent =>
      'Bu, yukarıdaki özel anahtar değil.';

  @override
  String get srvBackupEncryptionUse => 'Yedekleri bu anahtarla şifrele';

  @override
  String get srvBackupEncryptionRemoveOne =>
      'Bundan sonraki yedekler bu anahtarla açılamaz. Kaldırılsın mı?';

  @override
  String get srvBackupEncryptionRemoveLast =>
      'Bu son anahtar: yedekler artık şifrelenmez ve .env içlerinde olmaz. Kaldırılsın mı?';

  @override
  String get srvBackupEncryptionRemoveConfirm => 'Anahtarı kaldır';

  @override
  String get srvBackupRun => 'Şimdi yedek al';

  @override
  String get srvBackupRunning => 'Yedek alınıyor…';

  @override
  String get srvBackupRequestDone => 'Yedek yazıldı:';

  @override
  String get srvBackupRequestFailed => 'Yedek alınamadı:';

  @override
  String get srvUpdaterTitle => 'Güncelleme zamanı';

  @override
  String get srvUpdaterDescription =>
      'openlog-updater yeni sürümlere ne zaman bakar ve ne zaman kurabilir.';

  @override
  String get srvUpdaterNone =>
      'Bu ayarları okuyan bir openlog-updater çalışmıyor.';

  @override
  String get srvUpdaterInterval => 'Kontrol aralığı';

  @override
  String get srvUpdaterIntervalHelp =>
      '5m ile 168h arası. Boş: her saat. Kubernetes\'te CronJob\'un zamanlaması geçerlidir.';

  @override
  String get srvUpdaterWindow => 'Bakım penceresi (UTC)';

  @override
  String get srvUpdaterWindowHelp =>
      'Örneğin sat,sun 02:00-05:00; mon-fri 03:00-04:00. Boş: her zaman.';

  @override
  String get srvTab => 'Sunucu';

  @override
  String get srvChange => 'Değiştir';

  @override
  String get srvForbidden =>
      'Sunucunun ayarlarını yalnızca onu güncelleyebilenler görür.';

  @override
  String get srvKeyPickFile => 'Kaydedilen dosyayı seç';

  @override
  String get srvKeySaveFile => 'Dosya olarak kaydet';

  @override
  String get srvKeyFromFile => 'Dosyada anahtar var.';

  @override
  String get srvKeyLeave =>
      'Yeni anahtar henüz kullanılmıyor. Çıkarsanız kaybolur.';

  @override
  String get srvNever => 'hiç';

  @override
  String get srvKeepInvalid => '1 ile 365 arasında bir tam sayı.';

  @override
  String get fieldRequired => 'Zorunlu.';

  @override
  String get fileSaved => 'Kaydedildi.';

  @override
  String get fileNotSaved => 'Dosya bu telefona kaydedilemedi.';

  @override
  String get storageBroken => 'Disk okunamıyor.';

  @override
  String get storageForbidden => 'Rolünüz disk durumunu görmeye yetmiyor.';

  @override
  String get settingsSso => 'SSO';

  @override
  String get ssoUnavailable =>
      'SSO kullanılamıyor: sunucunun genel adresi (OPENLOG_PUBLIC_URL) ayarlı değil.';

  @override
  String get ssoConnections => 'Bağlantılar';

  @override
  String get ssoNoConnections => 'Tanımlı SSO bağlantısı yok.';

  @override
  String get ssoDomains => 'Alan adları';

  @override
  String get ssoRoleMappings => 'Grup eşlemeleri';

  @override
  String get ssoForbidden => 'Rolünüz SSO ayarlarını görmeye yetmiyor.';

  @override
  String get ssoConnectionAcsUrl => 'Assertion consumer service (ACS) URL\'si';

  @override
  String get ssoConnectionAllowExternalInvitations =>
      'Başka organizasyonların davetlerinin parolayla kabul edilmesine izin ver';

  @override
  String get ssoConnectionAllowExternalInvitationsHint =>
      'Alan adı bu bağlantı üzerinden giriş yapan üyeler, başka organizasyonların davetlerini parolayla kabul edebilir.';

  @override
  String get ssoConnectionAllowIdpInitiated =>
      'IdP tarafından başlatılan girişe izin ver';

  @override
  String get ssoConnectionAllowIdpInitiatedHint =>
      'Kimlik sağlayıcının uygulama başlatıcısından başlayan girişler tarayıcıya bağlanamaz; gerekmedikçe kapalı tutun.';

  @override
  String get ssoConnectionAllowUnsignedMetadata =>
      'İmzasız metadata\'ya izin ver';

  @override
  String get ssoConnectionAllowUnsignedMetadataHint =>
      'Yalnızca metadata\'sını imzalamayan kimlik sağlayıcılar için. Yeni imzalama sertifikaları veya uç noktalar bu durumda onayınızı bekler.';

  @override
  String ssoConnectionAttributeDefault(String value) {
    return 'Varsayılan: $value';
  }

  @override
  String get ssoConnectionBack => 'Geri';

  @override
  String get ssoConnectionBackchannelLogoutUri =>
      'Arka kanal (back-channel) çıkış URI\'si';

  @override
  String get ssoConnectionCertificate => 'Hizmet sağlayıcı sertifikası';

  @override
  String get ssoConnectionCheckFailed => 'Başarısız';

  @override
  String get ssoConnectionCheckOk => 'Tamam';

  @override
  String get ssoConnectionClientId => 'İstemci ID';

  @override
  String get ssoConnectionClientSecret => 'İstemci gizli anahtarı';

  @override
  String get ssoConnectionClientSecretKeep =>
      'Kayıtlı bir gizli anahtar var. Korumak için boş bırakın.';

  @override
  String get ssoConnectionClientSecretRemove =>
      'Kayıtlı gizli anahtarı sil (PKCE\'li açık istemci)';

  @override
  String get ssoConnectionDefaultRole => 'Varsayılan rol';

  @override
  String get ssoConnectionDefaultRoleHint =>
      'Hiçbir grup eşlemesi uymadığında yeni üyelerin rolü.';

  @override
  String get ssoConnectionDelete => 'Bağlantıyı sil';

  @override
  String get ssoConnectionDeleteBody =>
      'Bu bağlantıdan açılan oturumlar hemen sonlanır. Ayarları geri getirilemez.';

  @override
  String get ssoConnectionDescription =>
      'Bir OIDC veya SAML 2.0 kimlik sağlayıcısı bağlayın (Okta, Microsoft Entra ID, Google Workspace, Keycloak …).';

  @override
  String ssoConnectionEditTitle(String name) {
    return 'Bağlantıyı düzenle: $name';
  }

  @override
  String get ssoConnectionEmailAttribute => 'E-posta niteliği';

  @override
  String get ssoConnectionEnabled => 'Bu bağlantıyla girişi etkinleştir';

  @override
  String get ssoConnectionEntityId => 'Entity ID (hedef kitle)';

  @override
  String get ssoConnectionFrontchannelLogoutUri =>
      'Ön kanal (front-channel) çıkış URI\'si';

  @override
  String get ssoConnectionGroupsAttribute => 'Grup niteliği';

  @override
  String get ssoConnectionIdpCert => 'IdP imzalama sertifikası (SHA-256)';

  @override
  String ssoConnectionIdpCertExpires(String date) {
    return 'Sertifika $date tarihine kadar geçerli';
  }

  @override
  String get ssoConnectionIdpEntityId => 'IdP entity ID';

  @override
  String get ssoConnectionIdpNoSlo =>
      'IdP metadata\'sında tekli çıkış hizmeti yok: her yerden çıkış yalnızca openlog oturumlarını sonlandırır.';

  @override
  String get ssoConnectionIdpSloUrl => 'IdP tekli çıkış URL\'si';

  @override
  String get ssoConnectionIdpSsoUrl => 'IdP giriş URL\'si';

  @override
  String get ssoConnectionIssuer => 'Issuer URL\'si';

  @override
  String get ssoConnectionIssuerHint =>
      'ör. https://acme.okta.com veya https://login.microsoftonline.com/<tenant>/v2.0';

  @override
  String get ssoConnectionJit =>
      'İlk girişte üye oluştur (just-in-time provisioning)';

  @override
  String get ssoConnectionLastTest => 'Son deneme girişi';

  @override
  String get ssoConnectionLastTestFailed => 'Başarısız';

  @override
  String get ssoConnectionLastTestOk => 'Başarılı';

  @override
  String get ssoConnectionLastTestOutdated =>
      'Bu denemeden sonra ayarlar değişti.';

  @override
  String get ssoConnectionLogoutRedirects => 'Çıkış yönlendirme yolları';

  @override
  String get ssoConnectionLogoutRedirectsHint =>
      'Her satıra bir göreli yol, ör. /gorusuruz. Her yerden çıkıştan sonra kimlik sağlayıcı bu sayfalara dönebilir; /login her zaman izinlidir.';

  @override
  String get ssoConnectionLogoutUrisHint =>
      'Kimlik sağlayıcıda çıkış yapıldığında openlog oturumlarının da sonlanması için bunlardan birini (oturum gerekli seçeneğiyle) kaydedin.';

  @override
  String get ssoConnectionLogoutUrisSaveFirst =>
      'Arka kanal ve ön kanal çıkış URI\'leri bağlantı kaydedildikten sonra gösterilir.';

  @override
  String get ssoConnectionMaxAge1h => '1 saat';

  @override
  String get ssoConnectionMaxAge24h => '24 saat';

  @override
  String get ssoConnectionMaxAge7d => '7 gün';

  @override
  String get ssoConnectionMaxAge8h => '8 saat';

  @override
  String get ssoConnectionMaxAgeNone => 'Sunucu varsayılanı';

  @override
  String get ssoConnectionMetadataHint =>
      'Metadata URL\'sini girin veya metadata XML\'ini yapıştırın.';

  @override
  String get ssoConnectionMetadataSigningCert =>
      'Metadata imzalama sertifikası (PEM)';

  @override
  String get ssoConnectionMetadataSigningCertHint =>
      'URL\'den alınan metadata\'nın imzalanması gereken sertifika. Sabitlenmiş sertifikayı korumak için boş bırakın; imzalı metadata ilk kayıtta imzalayanını sabitler.';

  @override
  String get ssoConnectionMetadataSigningPinned =>
      'Sabitlenmiş metadata imzalama sertifikası (SHA-256)';

  @override
  String get ssoConnectionMetadataStored =>
      'IdP metadata kayıtlı; korumak için ikisini de boş bırakın.';

  @override
  String get ssoConnectionMetadataUrl => 'Hizmet sağlayıcı metadata URL\'si';

  @override
  String get ssoConnectionMetadataUrlLabel => 'IdP metadata URL\'si';

  @override
  String get ssoConnectionMetadataXml => 'IdP metadata XML\'i';

  @override
  String get ssoConnectionName => 'Görünen ad';

  @override
  String get ssoConnectionNameAttribute => 'Ad niteliği';

  @override
  String get ssoConnectionNewTitle => 'Yeni bağlantı';

  @override
  String get ssoConnectionNext => 'İleri';

  @override
  String get ssoConnectionOidc => 'OpenID Connect';

  @override
  String get ssoConnectionOidcHelp =>
      'PKCE ile yetkilendirme kodu akışı. Sağlayıcınız destekliyorsa önerilir.';

  @override
  String get ssoConnectionPendingChanged =>
      'İmzasız metadata artık başka imzalama sertifikaları veya uç noktalar içeriyor. Onaylamadan önce kimlik sağlayıcınızla doğrulayın.';

  @override
  String get ssoConnectionPendingConfirm => 'Değişikliği onayla';

  @override
  String get ssoConnectionPendingConfirmed => 'Metadata değişikliği uygulandı.';

  @override
  String get ssoConnectionPendingSigner => 'Yeni metadata imzalama sertifikası';

  @override
  String get ssoConnectionPendingSignerChanged =>
      'Metadata sabitlenmemiş bir sertifikayla imzalanmış. Onaylamadan önce parmak izini kimlik sağlayıcınızla doğrulayın.';

  @override
  String get ssoConnectionPendingTitle =>
      'Bir IdP metadata değişikliği onay bekliyor';

  @override
  String get ssoConnectionPostLogoutRedirectUri =>
      'Çıkış sonrası yönlendirme URI\'si';

  @override
  String get ssoConnectionRedirectUri => 'Yönlendirme URI\'si';

  @override
  String get ssoConnectionRelayStates =>
      'İzin verilen başlangıç sayfaları (RelayState)';

  @override
  String get ssoConnectionRelayStatesHint =>
      'Her satıra bir göreli yol, ör. /hosts';

  @override
  String get ssoConnectionRequireEmailVerified =>
      'Sağlayıcıdan email_verified=true iste';

  @override
  String get ssoConnectionSaml => 'SAML 2.0';

  @override
  String get ssoConnectionSamlHelp =>
      'İmzalı onaylar: HTTP-Redirect istek, HTTP-POST yanıt.';

  @override
  String get ssoConnectionSamlSaveFirst =>
      'SAML hizmet sağlayıcı değerleri bağlantı ilk kez kaydedildiğinde oluşturulur.';

  @override
  String get ssoConnectionSave => 'Bağlantıyı kaydet';

  @override
  String get ssoConnectionSaved => 'Bağlantı kaydedildi.';

  @override
  String get ssoConnectionScopes => 'Ek kapsamlar';

  @override
  String get ssoConnectionScopesHint => 'Boşlukla ayrılmış, ör. groups';

  @override
  String get ssoConnectionSessionMaxAge => 'En uzun oturum süresi';

  @override
  String get ssoConnectionSessionMaxAgeHint =>
      'Bu süreden sonra kullanıcılar kimlik sağlayıcıda yeniden giriş yapar.';

  @override
  String get ssoConnectionSignRequests => 'Kimlik doğrulama isteklerini imzala';

  @override
  String get ssoConnectionSloSoapUrl => 'SOAP tekli çıkış URL\'si (arka kanal)';

  @override
  String get ssoConnectionSloUrl => 'Tekli çıkış (single logout) URL\'si';

  @override
  String get ssoConnectionSpIntro =>
      'openlog\'u kimlik sağlayıcınıza bu değerlerle kaydedin.';

  @override
  String get ssoConnectionStepIdentityProvider => 'Kimlik sağlayıcı';

  @override
  String get ssoConnectionStepProtocol => 'Protokol';

  @override
  String get ssoConnectionStepServiceProvider => 'Hizmet sağlayıcı';

  @override
  String get ssoConnectionStepUsers => 'Kullanıcılar ve roller';

  @override
  String get ssoConnectionStepsLabel => 'Kurulum adımları';

  @override
  String get ssoConnectionTestChecks => 'Yapılandırmayı kontrol et';

  @override
  String get ssoConnectionTestSignIn => 'Deneme girişi';

  @override
  String get ssoConnectionTestSignInHint =>
      'Oturum veya üye oluşturmadan kimlik sağlayıcıda giriş yaptırır. Zorunlu kılmak için mevcut ayarların başarılı bir denemesi gerekir.';

  @override
  String get ssoConnectionTestTitle => 'Bağlantıyı dene';

  @override
  String ssoConnectionTestedAs(String email, String role) {
    return '$email olarak $role rolüyle giriş yapıldı.';
  }

  @override
  String ssoConnectionTestedGroups(String groups) {
    return 'Gruplar: $groups';
  }

  @override
  String get ssoConnectionTestedNoGroups => 'Sağlayıcı grup göndermedi.';

  @override
  String get ssoConnectionsAdd => 'Bağlantı ekle';

  @override
  String get ssoConnectionsDefault => 'Varsayılan';

  @override
  String get ssoConnectionsDescription =>
      'Doğrulanmış her alan adı tek bir bağlantı üzerinden giriş yapar. Atanmamış alan adları varsayılan bağlantıyı kullanır.';

  @override
  String get ssoConnectionsDisable => 'Devre dışı bırak';

  @override
  String get ssoConnectionsDisabled => 'Devre dışı';

  @override
  String get ssoConnectionsEdit => 'Düzenle';

  @override
  String get ssoConnectionsEnable => 'Etkinleştir';

  @override
  String get ssoConnectionsEnabled => 'Etkin';

  @override
  String get ssoConnectionsEnforced => 'Zorunlu';

  @override
  String get ssoConnectionsHealthError => 'Hata';

  @override
  String get ssoConnectionsHealthOk => 'Sağlıklı';

  @override
  String get ssoConnectionsHealthUnknown => 'Henüz kontrol edilmedi';

  @override
  String get ssoConnectionsHealthWarning => 'Uyarı';

  @override
  String get ssoConnectionsLastChecked => 'Son kontrol';

  @override
  String get ssoConnectionsRefresh => 'Şimdi yenile';

  @override
  String get ssoConnectionsTitle => 'Bağlantılar';

  @override
  String get ssoDomainsAdd => 'Alan adı ekle';

  @override
  String get ssoDomainsCheckDns => 'DNS\'i kontrol et';

  @override
  String get ssoDomainsConnection => 'Bağlantı';

  @override
  String get ssoDomainsDefaultConnection => 'Varsayılan bağlantı';

  @override
  String get ssoDomainsDescription =>
      'Organizasyonunuzun e-posta alan adlarını sahiplenin. SSO ile yalnızca doğrulanmış alan adındaki adresler giriş yapabilir ve SCIM ile yalnızca bunlar eklenebilir.';

  @override
  String get ssoDomainsDnsHint =>
      'Bu DNS TXT kaydını oluşturun, ardından DNS\'i kontrol edin.';

  @override
  String ssoDomainsEmailSent(String address) {
    return 'Doğrulama e-postası $address adresine gönderildi.';
  }

  @override
  String get ssoDomainsEmailTo => 'Veya bağlantıyı şu adrese gönderin';

  @override
  String get ssoDomainsEmpty => 'Henüz sahiplenilmiş alan adı yok.';

  @override
  String get ssoDomainsLabel => 'Alan adı';

  @override
  String get ssoDomainsPending => 'Doğrulanmadı';

  @override
  String get ssoDomainsPlaceholder => 'ornek.com';

  @override
  String get ssoDomainsRecordName => 'Kayıt adı';

  @override
  String get ssoDomainsRecordValue => 'Kayıt değeri';

  @override
  String get ssoDomainsRemove => 'Kaldır';

  @override
  String get ssoDomainsRemoveBody =>
      'Bu alan adındaki kişiler artık tek oturum açma ile giremez.';

  @override
  String get ssoDomainsSendEmail => 'E-posta gönder';

  @override
  String get ssoDomainsTitle => 'Doğrulanmış alan adları';

  @override
  String get ssoDomainsVerified => 'Doğrulandı';

  @override
  String get ssoDomainsViaDns => 'DNS TXT kaydıyla';

  @override
  String get ssoDomainsViaEmail => 'e-postayla';

  @override
  String get ssoEmailRequired => 'İş e-posta adresinizi girin.';

  @override
  String get ssoEnforcementActive => 'Tek oturum açma zorunlu.';

  @override
  String get ssoEnforcementBreakGlass => 'Acil durum sahipleri';

  @override
  String get ssoEnforcementBreakGlassHint =>
      'Kimlik sağlayıcı erişilemezse bu sahipler parolayla giriş yapabilir.';

  @override
  String get ssoEnforcementConfirm =>
      'Etkilenen üyelerin parolayla açılmış oturumları erişimi hemen kaybeder.';

  @override
  String get ssoEnforcementConfirmButton => 'Şimdi zorunlu kıl';

  @override
  String get ssoEnforcementConnection => 'Bağlantı';

  @override
  String get ssoEnforcementDescription =>
      'Zorunluluk, doğrulanmış e-posta alan adı bu bağlantı üzerinden giriş yapan üyelere uygulanır: bu üyeler SSO ile giriş yapmak zorundadır. Seçtiğiniz acil durum sahipleri parolayla girmeye devam edebilir.';

  @override
  String get ssoEnforcementDisable => 'Zorunluluğu kaldır';

  @override
  String get ssoEnforcementEnforce => 'SSO\'yu zorunlu kıl';

  @override
  String get ssoEnforcementInactive => 'Tek oturum açma isteğe bağlı.';

  @override
  String get ssoEnforcementOwnerOnly =>
      'Zorunluluğu yalnızca sahipler değiştirebilir.';

  @override
  String get ssoEnforcementPrerequisites => 'Zorunlu kılmadan önce';

  @override
  String get ssoEnforcementReqBreakGlass =>
      'En az bir acil durum sahibi seçili';

  @override
  String get ssoEnforcementReqDomain =>
      'Doğrulanmış en az bir alan adı bu bağlantı üzerinden giriş yapıyor';

  @override
  String get ssoEnforcementReqEnabled => 'Bağlantı etkin';

  @override
  String get ssoEnforcementReqTested =>
      'Mevcut ayarların deneme girişi başarılı';

  @override
  String get ssoEnforcementSaveBreakGlass => 'Acil durum sahiplerini kaydet';

  @override
  String get ssoEnforcementTitle => 'Tek oturum açmayı zorunlu kıl';

  @override
  String get ssoEnforcementYou => '(siz)';

  @override
  String get ssoLoginBack => 'Parolayla giriş yap';

  @override
  String get ssoLoginButton => 'SSO ile devam et';

  @override
  String get ssoLoginContinue => 'Devam';

  @override
  String get ssoLoginDescription =>
      'İş e-posta adresinizi girin. Organizasyonunuzun kimlik sağlayıcısında devam edeceksiniz.';

  @override
  String get ssoLoginEmailLabel => 'İş e-postası';

  @override
  String get ssoLoginErrorsAccountDisabled => 'Bu hesap devre dışı.';

  @override
  String get ssoLoginErrorsDeprovisioned =>
      'Erişiminiz organizasyonunuzun kullanıcı yönetimi tarafından kaldırıldı.';

  @override
  String get ssoLoginErrorsDisabled =>
      'Organizasyonunuz için tek oturum açma etkin değil.';

  @override
  String get ssoLoginErrorsDomainNotVerified =>
      'E-posta alan adınız bu organizasyon için doğrulanmamış.';

  @override
  String get ssoLoginErrorsEmailMissing =>
      'Kimlik sağlayıcınız e-posta adresi göndermedi. Yöneticinize başvurun.';

  @override
  String get ssoLoginErrorsEmailNotVerified =>
      'Kimlik sağlayıcınız e-posta adresinizi doğrulamamış.';

  @override
  String get ssoLoginErrorsExpired =>
      'Giriş süresi doldu veya başka bir tarayıcıda başlatıldı. Lütfen tekrar deneyin.';

  @override
  String get ssoLoginErrorsIdpError =>
      'Kimlik sağlayıcınız girişi tamamlamadı.';

  @override
  String get ssoLoginErrorsInvalidRequest =>
      'Giriş isteği geçersizdi. Lütfen tekrar deneyin.';

  @override
  String get ssoLoginErrorsInvalidResponse =>
      'Kimlik sağlayıcınızın yanıtı doğrulanamadı. Yöneticinize başvurun.';

  @override
  String get ssoLoginErrorsNotMember =>
      'Bu organizasyona erişiminiz yok. Bir yöneticiden sizi eklemesini isteyin.';

  @override
  String get ssoLoginErrorsReplay =>
      'Bu giriş yanıtı zaten kullanıldı. Lütfen yeniden giriş yapın.';

  @override
  String get ssoLoginErrorsUnavailable =>
      'Tek oturum açma geçici olarak kullanılamıyor. Daha sonra tekrar deneyin.';

  @override
  String get ssoLoginErrorsUserLimit =>
      'Organizasyonunuz planının kullanıcı sınırına ulaştı. Bir sahipten planı yükseltmesini isteyin veya destekle iletişime geçin.';

  @override
  String get ssoLoginInBrowser =>
      'Açılan tarayıcıda devam edin, sonra buraya dönün.';

  @override
  String ssoLoginInviteClaimed(String org, String email) {
    return '$org, $email için tek oturum açma kullanıyor.';
  }

  @override
  String get ssoLoginInviteOtherOrg =>
      'Organizasyonunuz tek oturum açmayı zorunlu kılıyor; davet eden organizasyondan başka bir adresi davet etmesini isteyin.';

  @override
  String get ssoLoginInviteSameOrg =>
      'Daveti kabul etmek için tek oturum açma ile giriş yapın.';

  @override
  String get ssoLoginLogoutOk =>
      'openlog\'dan ve kimlik sağlayıcınızdan çıkış yaptınız.';

  @override
  String get ssoLoginLogoutPartial =>
      'openlog\'dan çıkış yaptınız, ancak kimlik sağlayıcı çıkışı onaylamadı. IdP oturumunu sonlandırmak için tarayıcıyı kapatın.';

  @override
  String get ssoLoginNoBrowser =>
      'Telefon, oturum açmak için bir tarayıcı açamadı.';

  @override
  String get ssoLoginNotConfigured =>
      'Bu e-posta alan adı için tek oturum açma ayarlı değil. Parolanızla giriş yapın.';

  @override
  String get ssoLoginOlderServer =>
      'Bu sunucu uygulamada tek oturum açmayı henüz desteklemiyor. Sunucuyu güncelleyin ya da web konsolunu kullanın.';

  @override
  String get ssoLoginRedirecting => 'Yönlendiriliyor…';

  @override
  String get ssoLoginRequired =>
      'Organizasyonunuz tek oturum açmayı zorunlu kılıyor.';

  @override
  String get ssoLoginTitle => 'Tek oturum açma ile giriş';

  @override
  String get ssoMappingsAdd => 'Eşleme ekle';

  @override
  String get ssoMappingsDescription =>
      'Kimlik sağlayıcı gruplarını (OIDC claim, SAML niteliği veya SCIM grup adı) rollere eşleyin. Uyan en yüksek rol geçerlidir; sahiplerin rolü asla değiştirilmez.';

  @override
  String get ssoMappingsEmpty =>
      'Eşleme yok: üyeler katıldıklarında aldıkları rolü korur.';

  @override
  String get ssoMappingsFallbackHint =>
      'Kendi eşlemeleri olmayan bir bağlantı, organizasyon genelindeki eşlemeleri kullanır.';

  @override
  String get ssoMappingsGroup => 'Grup';

  @override
  String get ssoMappingsOrgWide => 'Tüm organizasyon';

  @override
  String get ssoMappingsRemove => 'Eşlemeyi kaldır';

  @override
  String get ssoMappingsRole => 'Rol';

  @override
  String get ssoMappingsSave => 'Eşlemeleri kaydet';

  @override
  String get ssoMappingsSaved => 'Eşlemeler kaydedildi.';

  @override
  String get ssoMappingsScope => 'Geçerli olduğu yer';

  @override
  String get ssoMappingsTitle => 'Rol eşlemeleri';

  @override
  String get ssoScimBaseUrl => 'SCIM temel URL\'si';

  @override
  String get ssoScimCreate => 'SCIM token oluştur';

  @override
  String get ssoScimDescription =>
      'Kimlik sağlayıcınız üyeleri oluşturabilir, güncelleyebilir ve devre dışı bırakabilir. Devre dışı bırakılan üyeler erişimi hemen kaybeder.';

  @override
  String get ssoScimDisabled =>
      'Bu sunucuda SCIM kapalı (OPENLOG_SCIM_ENABLED).';

  @override
  String get ssoScimEmpty => 'SCIM token yok.';

  @override
  String get ssoScimRevokeBody =>
      'Kimlik sağlayıcı artık bununla üye oluşturamaz, değiştiremez ya da devre dışı bırakamaz.';

  @override
  String get ssoScimTitle => 'SCIM ile kullanıcı yönetimi';

  @override
  String get ssoScimTokenCreated => 'SCIM token';

  @override
  String get ssoScimTokenName => 'Token adı';

  @override
  String get ssoScimTokenPlaceholder => 'ör. Okta provisioning';

  @override
  String get ssoSecretsUnencrypted =>
      'OPENLOG_SSO_SECRET_KEY veya OPENLOG_KEY_HASH_SECRET ayarlı değil: istemci gizli anahtarları ve SAML anahtarları şifrelenmeden saklanıyor.';

  @override
  String get ssoVerifyDomainInvalid =>
      'Doğrulama bağlantısı geçersiz veya süresi dolmuş.';

  @override
  String ssoVerifyDomainSuccess(String domain) {
    return '$domain alan adı doğrulandı.';
  }

  @override
  String get privacySsoReauth =>
      'Bu hesabın parolası yok; sunucu yakın zamanlı bir SSO girişi istiyor.';

  @override
  String get privacyDelete => 'Sil';

  @override
  String privacyUnverified(String email) {
    return '$email adresi doğrulanmadı.';
  }

  @override
  String get privacyResend => 'Doğrulama e-postasını yeniden gönder';

  @override
  String get privacyVerificationSent => 'Doğrulama e-postası gönderildi.';

  @override
  String get exportsExportTitle => 'Veri dışa aktarma';

  @override
  String get exportsExportDescription =>
      'Organizasyonun verisini indirin: üyeler, davetler, anahtar metaverisi, dashboard\'lar, alarmlar, tek oturum açma ayarları ve denetim kaydı JSON olarak, isteğe bağlı olarak bir zaman aralığının telemetrisi. Sırlar hiçbir zaman dahil edilmez. Arşiv size süreli bir bağlantıyla e-postayla gönderilir.';

  @override
  String get exportsSignals => 'Telemetri';

  @override
  String get exportsSignalLogs => 'Loglar';

  @override
  String get exportsSignalTraces => 'Trace\'ler';

  @override
  String get exportsSignalMetrics => 'Metrikler';

  @override
  String get exportsFrom => 'Başlangıç';

  @override
  String get exportsTo => 'Bitiş';

  @override
  String get exportsNoTelemetry =>
      'Telemetri seçilmezse yalnızca organizasyonun ayarları ve kayıtları dışa aktarılır.';

  @override
  String get exportsRequest => 'Dışa aktarma iste';

  @override
  String get exportsRequested =>
      'Dışa aktarma sıraya alındı. Hazır olduğunda indirme bağlantısını içeren bir e-posta alırsınız.';

  @override
  String get exportsEmpty => 'Henüz dışa aktarma yok.';

  @override
  String get exportsStatusPending => 'Sırada';

  @override
  String get exportsStatusRunning => 'Hazırlanıyor';

  @override
  String get exportsStatusCompleted => 'Hazır';

  @override
  String get exportsStatusFailed => 'Başarısız';

  @override
  String get exportsStatusExpired => 'Süresi doldu';

  @override
  String get exportsCreated => 'İstendi';

  @override
  String get exportsExpires => 'Şu tarihe kadar';

  @override
  String get exportsTruncated =>
      'Eksik: boyut veya satır sınırına ulaşıldı (manifest.json\'a bakın)';

  @override
  String get exportsDownload => 'İndir';

  @override
  String get exportsRangeInvalid => 'Bitiş, başlangıçtan sonra olmalı.';

  @override
  String get exportsDisabled => 'Bu sunucuda veri dışa aktarma kapalı.';

  @override
  String get supportTitle => 'openlog destek erişimi';

  @override
  String get supportDescription =>
      'openlog desteğinin bu organizasyonun salt okunur görünümünü sınırlı bir süre açmasına izin verin. Desteğin açtığı her sayfa denetim kaydına yazılır.';

  @override
  String supportActive(String date) {
    return 'Destek erişimine $date tarihine kadar izin verildi.';
  }

  @override
  String get supportInactive => 'Destek erişimine izin verilmiyor.';

  @override
  String get supportGrant24h => '24 saat izin ver';

  @override
  String get supportGrant7d => '7 gün izin ver';

  @override
  String get supportRevoke => 'Erişimi kaldır';

  @override
  String get supportOwnersOnly =>
      'Destek erişimini yalnız sahipler değiştirebilir.';

  @override
  String get supportRevokeBody =>
      'openlog desteği bu organizasyonu artık açamaz.';

  @override
  String get privacyExport => 'Verilerimin kopyası';

  @override
  String get privacyExportHint =>
      'Profil, üyelikler, oturumlar, anahtarlar ve sizinle ilgili denetim kayıtları, arşiv olarak.';

  @override
  String get privacyExportRequest => 'Kopya iste';

  @override
  String get privacyExportQueued => 'İstek alındı; hazırlanınca e-posta gelir.';

  @override
  String privacyOrgDeletion(String org, String when) {
    return '$org silinmek üzere: $when kalıcı olarak gidiyor.';
  }

  @override
  String get privacyCancelDeletion => 'Silmeyi iptal et';

  @override
  String get privacyDangerous => 'Geri alınamaz';

  @override
  String get privacyDeleteOrg => 'Organizasyonu sil';

  @override
  String get privacyDeleteOrgTitle => 'Organizasyonu sil';

  @override
  String privacyDeleteOrgBody(String org, int days) {
    return '$org ve içindeki her şey $days gün sonra kalıcı olarak silinir. O zamana kadar iptal edebilirsiniz. Onaylamak için adını yazın.';
  }

  @override
  String get privacyDeleteAccount => 'Hesabımı sil';

  @override
  String get privacyDeleteAccountTitle => 'Hesabı sil';

  @override
  String get privacyDeleteAccountBody =>
      'Hesabınız ve kişisel verileriniz silinir. Onaylamak için e-posta adresinizi yazın.';

  @override
  String get alreadyVerified => 'Bu adres zaten doğrulanmış.';

  @override
  String get reauthNeeded =>
      'Kimliğinizi doğrulayın: parola yanlış ya da SSO oturumu çok eski.';

  @override
  String get filterAdd => 'Süzgeç';

  @override
  String get filterPickKey => 'Alan seç';

  @override
  String get filterSearchKey => 'Alan ara';

  @override
  String get filterSearchValue => 'Değer ara';

  @override
  String get filterBack => 'Alanlara dön';

  @override
  String get filterExists => 'Yalnızca var olanlar';

  @override
  String get filterApply => 'Uygula';

  @override
  String filterRecords(int count) {
    return '$count kayıt';
  }

  @override
  String filterDistinct(int count) {
    return '$count farklı değer';
  }

  @override
  String get filterEmptyValue => '(boş)';

  @override
  String get filterSampled =>
      'Örneklemden sayıldı; en sık görülenler listeleniyor.';

  @override
  String get logsTabRecords => 'Kayıtlar';

  @override
  String get logsTabPatterns => 'Desenler';

  @override
  String get patternsEmpty => 'Bu süzgeçle desen yok.';

  @override
  String patternsTotal(int count) {
    return '$count kayıt';
  }

  @override
  String patternsUnclassified(int count) {
    return '$count deseni olmayan';
  }

  @override
  String get patternsRollup => 'saatlik özetten';

  @override
  String get patternsTruncated => 'Desenlerin tamamı değil; süzgeci daraltın.';

  @override
  String patternsErrors(int count) {
    return '$count hata';
  }

  @override
  String volumeTotal(int count, String step) {
    return '$count kayıt · $step aralıklarla';
  }

  @override
  String volumeP95(String ms) {
    return 'p95 $ms ms';
  }

  @override
  String get metricExemplars => 'Örnek trace\'ler';

  @override
  String get metricExemplarsLoad => 'Bu metriğin arkasındaki trace\'leri getir';

  @override
  String metricExemplarsFailed(String message) {
    return 'Örnek trace\'ler alınamadı: $message';
  }

  @override
  String get metricExemplarsTruncated =>
      'Hepsi değil; aralıkta daha fazlası var.';

  @override
  String get correlationsTitle => 'Bu sırada değişenler';

  @override
  String get correlationsAbout =>
      'Olayın penceresinde, öncesine göre farklı davranan seriler.';

  @override
  String get correlationsLoad => 'Hesapla';

  @override
  String correlationsFailed(String message) {
    return 'Hesaplanamadı: $message';
  }

  @override
  String get correlationsNoRatio => 'oran yok';

  @override
  String correlationsMeans(String baseline, String window, String score) {
    return 'önce $baseline → sonra $window · skor $score';
  }

  @override
  String get savedViewsButton => 'Görünümler';

  @override
  String get savedViewsTitle => 'Kayıtlı görünümler';

  @override
  String get savedViewsEmpty =>
      'Henüz kayıtlı görünüm yok. Aşağıya bir ad yazıp ekrandaki filtreleri kaydedin.';

  @override
  String get savedViewsAbout =>
      'Filtreler bir adın altında saklanır; aynı görünüm tarayıcıda da açılır.';

  @override
  String get savedViewPrivate => 'Özel';

  @override
  String get savedViewOrg => 'Organizasyon';

  @override
  String get savedViewVisibility => 'Kimler görebilir';

  @override
  String get savedViewName => 'Ad';

  @override
  String get savedViewNameHint => 'ör. Ödeme hataları';

  @override
  String get savedViewSave => 'Görünümü kaydet';

  @override
  String get savedViewOverwrite => 'Üzerine yaz';

  @override
  String savedViewOverwriteHint(String name) {
    return 'Ekrandaki filtreleri $name görünümüne kaydet';
  }

  @override
  String get savedViewDelete => 'Sil';

  @override
  String get savedViewDeleteConfirm => 'Silinsin mi?';

  @override
  String savedViewApplied(String name) {
    return '$name uygulandı';
  }

  @override
  String savedViewGroupsIgnored(int count) {
    return 'Bu görünümün $count VEYA grubu telefonda gösterilemiyor; liste yalnızca VE koşullarıyla süzüldü.';
  }

  @override
  String get savedViewAllSpans =>
      'Bu görünüm tüm span\'leri istiyor; telefon her trace\'in yalnızca kök span\'ini listeler.';

  @override
  String get viewsFull =>
      'Organizasyonun kayıtlı görünüm sayısı sınırda (500). Kaydetmek için önce birini silin.';

  @override
  String get viewGone => 'Bu görünüm artık yok; listeyi yenileyin.';

  @override
  String get wizardTitle => 'Sorgu oluştur';

  @override
  String get wizardSubtitle =>
      'Neye bakmak istediğinizi seçin; OQL sizin için yazılır.';

  @override
  String get wizardDataType => 'Şuna bak';

  @override
  String get wizardTypeLog => 'Loglar';

  @override
  String get wizardTypeSpan => 'Span\'ler (tüm trace adımları)';

  @override
  String get wizardTypeTransaction => 'Transaction\'lar (istekler)';

  @override
  String get wizardTypeMetric => 'Metrikler';

  @override
  String get wizardTypeHost => 'Sunucular';

  @override
  String get wizardTypeContainer => 'Container\'lar';

  @override
  String get wizardMeasure => 'Göster';

  @override
  String get wizardMeasureCount => 'Kaç tane';

  @override
  String get wizardMeasureAverage => 'Ortalaması';

  @override
  String get wizardMeasureSum => 'Toplamı';

  @override
  String get wizardMeasureMin => 'En küçüğü';

  @override
  String get wizardMeasureMax => 'En büyüğü';

  @override
  String get wizardMeasureUnique => 'Farklı değer sayısı';

  @override
  String get wizardMeasureMedian => 'Ortanca değeri';

  @override
  String get wizardMeasurePercentile => 'Yüzdelikleri (50, 95, 99)';

  @override
  String get wizardMeasureLatest => 'En son değeri';

  @override
  String get wizardAttribute => 'Alan';

  @override
  String get wizardChooseAttribute => 'Bir alan seçin';

  @override
  String get wizardMetric => 'Metrik';

  @override
  String get wizardChooseMetric => 'Bir metrik seçin';

  @override
  String get wizardFilters => 'Yalnızca şu durumda';

  @override
  String get wizardAddFilter => 'Koşul ekle';

  @override
  String get wizardRemoveFilter => 'Koşulu kaldır';

  @override
  String get wizardFilterKey => 'Alan';

  @override
  String get wizardFilterOp => 'Koşul';

  @override
  String get wizardFilterValue => 'Değer';

  @override
  String get wizardOpEq => 'eşittir';

  @override
  String get wizardOpNeq => 'eşit değildir';

  @override
  String get wizardOpContains => 'içerir';

  @override
  String get wizardOpLike => 'kalıba uyar (% joker)';

  @override
  String get wizardOpGt => 'büyüktür';

  @override
  String get wizardOpGte => 'en az';

  @override
  String get wizardOpLt => 'küçüktür';

  @override
  String get wizardOpLte => 'en fazla';

  @override
  String get wizardOpNull => 'boştur';

  @override
  String get wizardOpNotNull => 'boş değildir';

  @override
  String get wizardGroupBy => 'Şuna göre ayır';

  @override
  String get wizardAddGroupBy => 'Ayırma ekle';

  @override
  String get wizardGroupByHint =>
      'Her değer için ayrı bir satır, örneğin her servis için.';

  @override
  String get wizardLimit => 'İlk';

  @override
  String get wizardTimeseries => 'Zamana göre göster';

  @override
  String get wizardRun => 'Sorguyu çalıştır';

  @override
  String get wizardReset => 'Baştan başla';

  @override
  String get wizardMissingAttribute => 'Ölçülecek alanı seçin.';

  @override
  String get wizardMissingMetric => 'Bir metrik seçin.';

  @override
  String get wizardNoOptions => 'Bu aralıkta gösterilecek bir şey yok.';

  @override
  String get queryProblems => 'Sorgu sorunları';

  @override
  String queryProblem(int line, int column, String message) {
    return 'Satır $line, sütun $column: $message';
  }

  @override
  String get queryError => 'Hata';

  @override
  String get queryWarning => 'Uyarı';

  @override
  String get queryExamples => 'Örnekler';

  @override
  String get queryExamplesHint =>
      'Birine dokununca çalışır; sonra düzenleyebilirsiniz.';

  @override
  String get queryExampleLogsBySeverity => 'Önem düzeyine göre log sayısı';

  @override
  String get queryExampleErrorsByService => 'Servis bazında hata logları';

  @override
  String get queryExampleSlowTransactions =>
      'En yavaş transaction\'lar (p50, p95)';

  @override
  String get queryExampleCpuByHost => 'Sunucu bazında CPU kullanımı';

  @override
  String get queryExampleDurationHistogram => 'İstek sürelerinin dağılımı';

  @override
  String get queryExampleTrafficVsYesterday => 'Trafiğin dünle karşılaştırması';

  @override
  String get profileTabFlame => 'Alev grafiği';

  @override
  String get profileTabFunctions => 'Fonksiyonlar';

  @override
  String get flameEmpty => 'Bu aralıkta örnek yok.';

  @override
  String get flameZoomHint =>
      'Yakınlaşmak için bir çerçeveye dokunun; adı için basılı tutun.';

  @override
  String get flameBack => 'Bir üste dön';

  @override
  String get flameZoom => 'yakınlaş';

  @override
  String flameShareOfAll(String share) {
    return 'profilin %$share\'i';
  }

  @override
  String flameTooNarrow(int count) {
    return '$count çerçeve bu genişlikte çizilemeyecek kadar dar; görmek için üstündeki bloğa dokunun.';
  }

  @override
  String savedViewKept(String name) {
    return '“$name” kaydedildi';
  }

  @override
  String get k8sTabOverview => 'Genel bakış';

  @override
  String get k8sTabWorkloads => 'İş yükleri';

  @override
  String get k8sTabPods => 'Pod\'lar';

  @override
  String get k8sTabNodes => 'Düğümler';

  @override
  String get k8sCluster => 'Küme';

  @override
  String get k8sAllClusters => 'Tüm kümeler';

  @override
  String get k8sAll => 'Hepsi';

  @override
  String get k8sEmpty => 'Henüz hiçbir küme veri göndermedi.';

  @override
  String get k8sNotReporting => 'Bildirmiyor';

  @override
  String get k8sNotReady => 'Hazır değil';

  @override
  String get k8sReady => 'Hazır';

  @override
  String get k8sUnknown => 'Bilinmiyor';

  @override
  String get k8sUnschedulable => 'Zamanlamaya kapalı';

  @override
  String get k8sHealthy => 'Sağlıklı';

  @override
  String get k8sDegraded => 'Bozulmuş';

  @override
  String get k8sUnavailable => 'Erişilemiyor';

  @override
  String get k8sNodesReady => 'Hazır düğüm';

  @override
  String get k8sPods => 'Pod';

  @override
  String get k8sPodsNotReady => 'Hazır olmayan pod';

  @override
  String get k8sPodsNotReadyHint => 'Çalışıyor ama hazır değil';

  @override
  String get k8sWorkloadsUnhealthy => 'Sorunlu iş yükü';

  @override
  String k8sOfTotal(int count) {
    return 'toplam $count içinde';
  }

  @override
  String k8sRunning(int count) {
    return '$count çalışıyor';
  }

  @override
  String get k8sCpu => 'CPU';

  @override
  String get k8sMemory => 'Bellek';

  @override
  String k8sOfAllocatable(String value, int ratio) {
    return '$value içinde %$ratio';
  }

  @override
  String get k8sWorkloadsByKind => 'Türüne göre iş yükleri';

  @override
  String get k8sNoWorkloads => 'Bu aralıkta iş yükü yok.';

  @override
  String k8sUnhealthyCount(int count) {
    return '$count sorunlu';
  }

  @override
  String get k8sWarningEvents => 'Uyarı olayları';

  @override
  String get k8sNoWarnings => 'Bu aralıkta uyarı olayı yok.';

  @override
  String k8sEventCount(int count) {
    return '×$count';
  }

  @override
  String get k8sNodes => 'Düğümler';

  @override
  String get k8sAllNodes => 'Tümü';

  @override
  String get k8sNoNodes => 'Bu aralıkta düğüm yok.';

  @override
  String get k8sNamespace => 'Ad alanı';

  @override
  String get k8sKind => 'Tür';

  @override
  String get k8sHealth => 'Sağlık';

  @override
  String get k8sPhase => 'Durum';

  @override
  String get k8sReplicas => 'Kopya';

  @override
  String get k8sRestarts => 'Yeniden başlatma';

  @override
  String get k8sWorkloadSearch => 'İş yükü ara';

  @override
  String get k8sPodSearch => 'Pod ara';

  @override
  String get k8sNodeSearch => 'Düğüm ara';

  @override
  String k8sShown(int shown, int total) {
    return '$total eşleşmenin $shown tanesi';
  }

  @override
  String get k8sCpuTrend => 'CPU';

  @override
  String get dbTabActivity => 'Etkinlik';

  @override
  String get dbTabQueries => 'Sorgular';

  @override
  String get dbTabSessions => 'Oturumlar';

  @override
  String get dbActivityTitle => 'Ortalama etkin oturum';

  @override
  String get dbActivityAbout =>
      'Bekleme türüne göre: veritabanı CPU\'da mı, kilitte mi, diskte mi.';

  @override
  String get dbNoSamples => 'Bu aralıkta oturum örneği yok.';

  @override
  String get dbWaits => 'Bekleme olayları';

  @override
  String get dbTopQueries => 'En çok örneklenen ifadeler';

  @override
  String get dbAas => 'ort. etkin oturum';

  @override
  String get dbNoQueries => 'Bu aralıkta ifade yok.';

  @override
  String get dbQuerySearch => 'İfade içinde ara';

  @override
  String get dbSortTime => 'Süre';

  @override
  String get dbSortCalls => 'Çağrı';

  @override
  String get dbSortAvg => 'Ortalama';

  @override
  String get dbSortRows => 'Satır';

  @override
  String get dbSortErrors => 'Hata';

  @override
  String get dbSortReads => 'Okuma';

  @override
  String get dbShare => 'Pay';

  @override
  String get dbThroughput => 'Hız';

  @override
  String get dbAvg => 'Ortalama';

  @override
  String get dbRowsPerCall => 'Çağrı başına satır';

  @override
  String get dbErrors => 'Hata';

  @override
  String dbPerSecond(String value) {
    return '$value/sn';
  }

  @override
  String get dbNoSessions => 'Şu anda açık oturum yok.';

  @override
  String dbSampledAt(String when) {
    return 'Örnek alındı: $when';
  }

  @override
  String get dbBlocking => 'Engelleyen oturumlar';

  @override
  String get dbSessions => 'Oturumlar';

  @override
  String dbBlocks(int count) {
    return '$count oturumu engelliyor';
  }

  @override
  String get dbQueryTitle => 'İfade';

  @override
  String get dbQueryCost => 'Maliyet';

  @override
  String get dbCalls => 'Çağrı';

  @override
  String get dbTotalTime => 'Toplam süre';

  @override
  String get dbRows => 'Satır';

  @override
  String get dbNoIndex => 'İndekssiz';

  @override
  String get dbCacheHit => 'Önbellek isabeti';

  @override
  String get dbAvgTrend => 'Ortalama süre';

  @override
  String get dbPlans => 'Planlar';

  @override
  String get dbCurrentPlan => 'güncel';

  @override
  String get dbPlanChanged => 'plan değişti';

  @override
  String get dbPlanCost => 'maliyet';

  @override
  String get dbCallers => 'Çağıran servisler';

  @override
  String get dbSourceApplications => 'Uygulamalardan';

  @override
  String get dbSourceServers => 'Sunuculardan';

  @override
  String get dbAppHint =>
      'Bu süreler uygulamaların ölçtüğü sürelerdir, ağı ve bağlantı beklemeyi de içerir. Bekleme nedenleri ve oturumlar sunucuya bağlantı ister: Sunuculardan sekmesine bakın.';

  @override
  String get dbAppSearch => 'Statement ara';

  @override
  String get dbAppServices => 'Servisler';

  @override
  String get dbAppPlan => 'Çalıştırma planı';

  @override
  String get dbAppGeneric =>
      'Genel plan: parametre değerleri olmadan üretildi, bu yüzden yavaş çağrının kullandığından farklı olabilir.';

  @override
  String get dbAppNoPlan =>
      'Yakalanmış plan yok. Planlar, açıklaması açık bir agent\'tan gelir; örneğin Go pgx paketindeki WithExplain.';

  @override
  String get dbAppEmpty =>
      'Bu aralıkta hiçbir uygulama veritabanı çağrısı göndermedi. APM agent\'ları bunları veritabanına bağlanmadan kendiliğinden raporlar.';

  @override
  String get dbServerView => 'Sunucu görünümü';

  @override
  String get dbNotMonitored => 'Veritabanı sunucusunda izlenmiyor';

  @override
  String get apmSortService => 'Servis';

  @override
  String get apmSortEnvironment => 'Ortam';

  @override
  String get apmSortThroughput => 'İstek hızı';

  @override
  String get apmSortErrorRate => 'Hata oranı';

  @override
  String get apmSortLastSeen => 'Son görülme';

  @override
  String get apmSortTransaction => 'Transaction';

  @override
  String get apmSortStatement => 'Sorgu';

  @override
  String get apmSortDatabase => 'Veritabanı';

  @override
  String get apmSortInstance => 'Instance';

  @override
  String get apmSortHost => 'Sunucu';

  @override
  String get apmSortCalls => 'Çağrı';

  @override
  String get apmSortAas => 'Ort. aktif oturum';

  @override
  String get apmSortTopWait => 'Baskın bekleme';

  @override
  String get apmSortWaitType => 'Bekleme türü';

  @override
  String get apmSortWaitEvent => 'Bekleme olayı';

  @override
  String get apmSortShare => 'Süre payı';

  @override
  String get apmSortStart => 'Başlangıç';

  @override
  String get apmSortDuration => 'Süre';

  @override
  String get deploymentsWindowLabel => 'Pencere';

  @override
  String get deploymentsWindow15m => '15 dakika';

  @override
  String get deploymentsWindow30m => '30 dakika';

  @override
  String get deploymentsWindow1h => '1 saat';

  @override
  String get deploymentsWindow3h => '3 saat';

  @override
  String get deploymentsNoNewErrors => 'Yeni hata grubu yok.';

  @override
  String get txRelatedLogs => 'İlgili loglar';

  @override
  String get txTraces => 'Bu transaction\'ın trace\'leri';

  @override
  String get txHistogram => 'Gecikme dağılımı';

  @override
  String get txLatency => 'Gecikme';

  @override
  String get txSlowest => 'En yavaş trace\'ler';

  @override
  String get txNoTraces => 'Bu aralıkta trace yok.';

  @override
  String get containersHost => 'Sunucu';

  @override
  String get containersAllHosts => 'Tüm sunucular';

  @override
  String get containersProject => 'Proje';

  @override
  String get containersAllProjects => 'Tüm projeler';

  @override
  String get containersNoProject => 'Projesiz';

  @override
  String get containersState => 'Durum';

  @override
  String get containersAllStates => 'Tüm durumlar';

  @override
  String get containersGroup => 'Grupla';

  @override
  String get containersUngrouped => 'Tek başına';

  @override
  String containersRunning(int running, int count) {
    return '$running/$count çalışıyor';
  }

  @override
  String containersShown(int shown, int total) {
    return '$total container\'ın $shown tanesi';
  }

  @override
  String get costsServices => 'Servisler';

  @override
  String get costsBuckets => 'Dağılım';

  @override
  String get costsBucketServices => 'Servisler';

  @override
  String get costsBucketServicesHelp =>
      'Bir APM servisine bağlı container\'lar.';

  @override
  String get costsBucketUnallocated => 'Atanmamış';

  @override
  String get costsBucketUnallocatedHelp =>
      'Servise bağlanmamış container\'lar.';

  @override
  String get costsBucketUnattributed => 'Container dışı';

  @override
  String get costsBucketUnattributedHelp =>
      'Hiçbir container\'ın açıklamadığı sunucu kullanımı.';

  @override
  String get costsBucketIdle => 'Boşta';

  @override
  String get costsBucketIdleHelp =>
      'Kimsenin kullanmadığı kapasite; servislere dağıtılmaz.';

  @override
  String get costsTrend => 'Eğilim';

  @override
  String get costsTrendTotal => 'toplam';

  @override
  String get costsTrendIdle => 'boşta';

  @override
  String get costsByService => 'Servis bazında';

  @override
  String costsContainers(int count) {
    return '$count container';
  }

  @override
  String get cloudTitle => 'Bulut bağlantıları';

  @override
  String get cloudOpen => 'Bulut bağlantıları';

  @override
  String get cloudOpenHint =>
      'Yönetilen servislerin metrikleri: AWS, Azure, GCP.';

  @override
  String get cloudEmpty => 'Henüz bulut bağlantısı yok.';

  @override
  String get cloudNoSecretsKey =>
      'Bu kurulumda OPENLOG_SECRETS_KEY yok; kimlik bilgisi saklanamadığı için bağlantı da kurulamaz.';

  @override
  String get cloudNoCredentials => 'Kimlik bilgisi yok';

  @override
  String get cloudStateOk => 'Çalışıyor';

  @override
  String get cloudStatePartial => 'Kısmi';

  @override
  String get cloudStateError => 'Hata';

  @override
  String get cloudStatePaused => 'Duraklatıldı';

  @override
  String get cloudStateUnknown => 'Henüz yok';

  @override
  String get cloudNever => 'hiç';

  @override
  String get cloudCollected => 'Toplanan';

  @override
  String cloudCollectedN(int count) {
    return '$count veri noktası';
  }

  @override
  String cloudApiCalls(int count) {
    return '$count API çağrısı';
  }

  @override
  String cloudThrottled(int count) {
    return '$count kez kısıtlandı';
  }

  @override
  String cloudNext(String when) {
    return 'sonraki $when';
  }

  @override
  String cloudConsecutiveErrors(int count) {
    return 'Üst üste $count hata; bir sonraki yoklama ertelendi.';
  }

  @override
  String cloudRegions(int count) {
    return '$count bölge';
  }

  @override
  String cloudSubscriptions(int count) {
    return '$count abonelik';
  }

  @override
  String cloudProjects(int count) {
    return '$count proje';
  }

  @override
  String cloudScopes(int count) {
    return '$count kapsam';
  }

  @override
  String cloudServices(int count) {
    return '$count servis';
  }

  @override
  String cloudEvery(int minutes) {
    return '$minutes dakikada bir';
  }

  @override
  String cloudCaps(int metrics, int calls) {
    return 'yoklama başına en çok $metrics metrik, $calls çağrı';
  }

  @override
  String get cloudRuns => 'Son yoklamalar';

  @override
  String get cloudNoRuns => 'Henüz yoklama yok.';

  @override
  String get cloudCheckCredentials => 'Bu sağlayıcı için zorunlu.';

  @override
  String get cloudCheckInterval =>
      '60 ile 86400 saniye arasında bir değer girin.';

  @override
  String get cloudCheckMaxCalls => '1 ile 5000 arasında bir değer girin.';

  @override
  String get cloudCheckMaxMetrics => '100 ile 200000 arasında bir değer girin.';

  @override
  String get cloudCheckRequired => 'Zorunlu.';

  @override
  String get cloudCheckScopes =>
      'En az bir kapsam girin; yalnızca harf, rakam, \'-\', \'_\' ve \'.\' kullanılabilir.';

  @override
  String get cloudCheckServices => 'En az bir servis seçin.';

  @override
  String get cloudCredentialAccessKeyId => 'Erişim anahtarı kimliği';

  @override
  String get cloudCredentialClientEmail => 'Servis hesabı e-postası';

  @override
  String get cloudCredentialClientId => 'Uygulama (client) kimliği';

  @override
  String get cloudCredentialClientSecret => 'İstemci parolası';

  @override
  String get cloudCredentialPrivateKey => 'Özel anahtar (PEM)';

  @override
  String get cloudCredentialSecretAccessKey => 'Gizli erişim anahtarı';

  @override
  String get cloudCredentialSessionToken => 'Oturum belirteci (isteğe bağlı)';

  @override
  String get cloudCredentialTenantId => 'Dizin (tenant) kimliği';

  @override
  String get cloudCredentialTokenUri => 'Token adresi (isteğe bağlı)';

  @override
  String cloudDeleteBody(String name) {
    return '“$name” artık yoklanmaz ve saklanan kimlik bilgileri silinir.';
  }

  @override
  String get cloudDeleteTitle => 'Bağlantı silinsin mi?';

  @override
  String get cloudDetailAllScopes => 'Tüm kapsamlar';

  @override
  String get cloudDetailFilterScope => 'Kapsam';

  @override
  String get cloudFormCreate => 'Bağlantı oluştur';

  @override
  String get cloudFormCreateTitle => 'Yeni bulut bağlantısı';

  @override
  String get cloudFormCredentialsKept =>
      'Kimlik bilgileri kayıtlı. Korumak için alanları boş bırakın, değiştirmek için yenilerini girin.';

  @override
  String get cloudFormCredentialsNever =>
      'Kimlik bilgileri şifrelenerek saklanır ve bir daha gösterilmez.';

  @override
  String get cloudFormCredentialsTitle => 'Kimlik bilgileri';

  @override
  String get cloudFormEditTitle => 'Bulut bağlantısını düzenle';

  @override
  String get cloudFormEnabled => 'Etkin';

  @override
  String get cloudFormEnabledHint =>
      'Duraklatılan bağlantı ayarlarını korur ama toplanmaz.';

  @override
  String get cloudFormInterval => 'Yoklama aralığı';

  @override
  String get cloudFormIntervalHint =>
      '1 dakika ile 1 gün arası; her kapsam kendi takvimiyle yoklanır';

  @override
  String get cloudFormLimitsTitle => 'Zamanlama ve sınırlar';

  @override
  String get cloudFormMaxCalls => 'Toplama başına sağlayıcı isteği';

  @override
  String get cloudFormMaxCallsHint =>
      '1–5000; bu API\'ler istek başına ücretlendirilir';

  @override
  String get cloudFormMaxMetrics => 'Toplama başına veri noktası';

  @override
  String get cloudFormMaxMetricsHint =>
      '100–200000; sınıra ulaşan toplama kısmi sayılır';

  @override
  String get cloudFormName => 'Ad';

  @override
  String get cloudFormProvider => 'Sağlayıcı';

  @override
  String get cloudFormSave => 'Kaydet';

  @override
  String get cloudFormScopesHint => 'Her satıra bir tane, örneğin eu-central-1';

  @override
  String get cloudFormServices => 'Servisler';

  @override
  String get cloudFormServicesHint => 'Bu hesaptan neyin toplanacağı';

  @override
  String get cloudFormTest => 'Bağlantıyı sına';

  @override
  String cloudFormTestOk(String scope) {
    return 'Kimlik bilgileri bu $scope için metrik okuyabiliyor.';
  }

  @override
  String get cloudFormTesting => 'Sınanıyor…';

  @override
  String get cloudNew => 'Yeni bağlantı';

  @override
  String get cloudReadOnly =>
      'Rolünüz bulut bağlantılarını görebilir ama değiştiremez.';

  @override
  String get cloudScopeManyProject => 'Projeler';

  @override
  String get cloudScopeManyRegion => 'Bölgeler';

  @override
  String get cloudScopeManyScope => 'Kapsamlar';

  @override
  String get cloudScopeManySubscription => 'Abonelikler';

  @override
  String get cloudScopeOneProject => 'Proje';

  @override
  String get cloudScopeOneRegion => 'Bölge';

  @override
  String get cloudScopeOneScope => 'Kapsam';

  @override
  String get cloudScopeOneSubscription => 'Abonelik';

  @override
  String get cloudServiceAzureCosmos => 'Cosmos DB';

  @override
  String get cloudServiceAzureFunctions => 'Functions';

  @override
  String get cloudServiceAzureSql => 'Azure SQL';

  @override
  String get cloudServiceAzureStorage => 'Depolama hesapları';

  @override
  String get cloudServiceAzureVm => 'Sanal makineler';

  @override
  String get cloudServiceCloudFunctions => 'Cloud Functions';

  @override
  String get cloudServiceCloudSql => 'Cloud SQL';

  @override
  String get cloudServiceDynamodb => 'DynamoDB';

  @override
  String get cloudServiceElasticache => 'ElastiCache';

  @override
  String get cloudServiceElb => 'Yük dengeleyiciler';

  @override
  String get cloudServiceGce => 'Compute Engine';

  @override
  String get cloudServiceGcs => 'Cloud Storage';

  @override
  String get cloudServiceLambda => 'Lambda';

  @override
  String get cloudServicePubsub => 'Pub/Sub';

  @override
  String get cloudServiceRds => 'RDS';

  @override
  String get cloudServiceS3 => 'S3';

  @override
  String get cloudServiceSqs => 'SQS';

  @override
  String get fleetRollout => 'Rollout';

  @override
  String get fleetNoRollout => 'Şu anda süren bir rollout yok.';

  @override
  String get fleetPause => 'Duraklat';

  @override
  String get fleetConfirmPause => 'Duraklat';

  @override
  String get fleetResume => 'Sürdür';

  @override
  String get fleetConfirmResume => 'Sürdür';

  @override
  String get fleetDeployNow => 'Hepsine şimdi';

  @override
  String get fleetConfirmDeployNow => 'Son dalgaya geç';

  @override
  String fleetRollback(String version) {
    return '$version sürümüne dön';
  }

  @override
  String get fleetConfirmRollback => 'Geri al';

  @override
  String get fleetHistory => 'Önceki rollout\'lar';

  @override
  String get fleetRolloutPatch => 'Yama rollout\'u';

  @override
  String fleetRolloutUpgrade(String version) {
    return '$version sürümüne yükseltme';
  }

  @override
  String fleetRolloutRollback(String version) {
    return '$version sürümüne dönüş';
  }

  @override
  String get fleetRolloutActive => 'Sürüyor';

  @override
  String get fleetRolloutPaused => 'Duraklatıldı';

  @override
  String get fleetRolloutHalted => 'Durduruldu';

  @override
  String get fleetRolloutCompleted => 'Tamamlandı';

  @override
  String get fleetRolloutSuperseded => 'Yerine yenisi geçti';

  @override
  String fleetWave(int wave, int total, int percent) {
    return '$wave/$total. dalga · agent\'ların %$percent\'i';
  }

  @override
  String fleetSucceeded(int count) {
    return '$count başarılı';
  }

  @override
  String fleetFailedCount(int count) {
    return '$count başarısız';
  }

  @override
  String fleetPending(int count) {
    return '$count bekliyor';
  }

  @override
  String fleetNextWave(String when) {
    return 'sonraki dalga $when';
  }

  @override
  String get fleetPolicy => 'Güncelleme politikası';

  @override
  String get fleetPolicyEdit => 'Politikayı düzenle';

  @override
  String get fleetModeOff => 'Kapalı';

  @override
  String get fleetModeNotify => 'Haber ver';

  @override
  String get fleetModeAuto => 'Otomatik';

  @override
  String fleetPinned(String version) {
    return '$version sürümüne sabit';
  }

  @override
  String fleetWaves(String waves) {
    return 'dalgalar: $waves%';
  }

  @override
  String fleetSoak(int minutes) {
    return '$minutes dk bekleme';
  }

  @override
  String fleetHalt(int percent) {
    return '%$percent hatada durur';
  }

  @override
  String fleetWindows(int count) {
    return '$count bakım penceresi';
  }

  @override
  String get fleetPolicyDescription =>
      'Bu organizasyonun tüm agent\'larına uygulanır. Agent\'lar değişikliği bir sonraki eşitlemede alır.';

  @override
  String get fleetPolicyMode => 'Mod';

  @override
  String get fleetPolicyModesOff => 'Kapalı';

  @override
  String get fleetPolicyModesNotify => 'Yalnızca bildir';

  @override
  String get fleetPolicyModesAuto => 'Otomatik';

  @override
  String get fleetPolicyModeHelpOff => 'Agent\'lar hiç güncellenmez.';

  @override
  String get fleetPolicyModeHelpNotify =>
      'Mevcut güncellemeleri gösterir, hiçbir şeyi değiştirmez.';

  @override
  String get fleetPolicyModeHelpAuto =>
      'Yeni sürümleri dalgalar halinde gönderir.';

  @override
  String get fleetPolicyChannel => 'Kanal';

  @override
  String get fleetPolicyChannelsStable => 'Kararlı';

  @override
  String get fleetPolicyChannelsBeta => 'Beta (kararlıyı da içerir)';

  @override
  String get fleetPolicyTarget => 'Hedef';

  @override
  String get fleetPolicyTargetsLatest => 'En yeni sürüm';

  @override
  String get fleetPolicyTargetsPatch => 'Çalışan minor sürümün en yeni yaması';

  @override
  String get fleetPolicyTargetsPinned => 'Sabit sürüm';

  @override
  String get fleetPolicyPinnedVersion => 'Sabit sürüm';

  @override
  String get fleetPolicyPinnedError => '0.4.0 gibi bir sürüm girin.';

  @override
  String get fleetPolicyWaves => 'Dalgalar (%)';

  @override
  String get fleetPolicyWavesHelp =>
      'Her dalgadaki agent oranı, ör. 10, 50, 100.';

  @override
  String get fleetPolicyWavesErrorsEmpty => 'En az bir dalga girin.';

  @override
  String get fleetPolicyWavesErrorsInvalid =>
      'Dalgalar 1 ile 100 arasında tam yüzdelerdir (en fazla 20).';

  @override
  String get fleetPolicyWavesErrorsOrder =>
      'Her dalga bir öncekinden büyük olmalıdır.';

  @override
  String get fleetPolicyWavesErrorsLast => 'Son dalga 100 olmalıdır.';

  @override
  String get fleetPolicySoak => 'Dalga bekleme süresi (dakika)';

  @override
  String get fleetPolicySoakHelp =>
      'Bir sonraki dalga başlamadan önce dalganın ne kadar süreceği.';

  @override
  String get fleetPolicySoakError => '0 ile 43200 arasında dakika girin.';

  @override
  String get fleetPolicyHaltRate => 'Başarısızlık oranında durdur (%)';

  @override
  String get fleetPolicyHaltRateHelp =>
      'Denenen güncellemelerin bu kadarı başarısız olursa rollout\'u durdurur (3 denemeden sonra değerlendirilir; öncesinde yalnızca bütün denemeler başarısızsa).';

  @override
  String get fleetPolicyHaltRateError => '0 ile 100 arasında bir yüzde girin.';

  @override
  String get fleetPolicyWindows => 'Bakım pencereleri (UTC)';

  @override
  String get fleetPolicyWindowsHelp =>
      'Güncellemeler yalnızca bir pencere içinde başlar. Pencere yoksa her zaman.';

  @override
  String fleetPolicyWindowLabel(String n) {
    return 'Pencere $n';
  }

  @override
  String get fleetPolicyAddWindow => 'Pencere ekle';

  @override
  String fleetPolicyRemoveWindow(String n) {
    return '$n. pencereyi kaldır';
  }

  @override
  String get fleetPolicyEveryDay => 'Gün seçilmedi: her gün';

  @override
  String get fleetPolicyStart => 'Başlangıç';

  @override
  String get fleetPolicyEnd => 'Bitiş';

  @override
  String get fleetPolicyWeekdaysMon => 'Pzt';

  @override
  String get fleetPolicyWeekdaysTue => 'Sal';

  @override
  String get fleetPolicyWeekdaysWed => 'Çar';

  @override
  String get fleetPolicyWeekdaysThu => 'Per';

  @override
  String get fleetPolicyWeekdaysFri => 'Cum';

  @override
  String get fleetPolicyWeekdaysSat => 'Cmt';

  @override
  String get fleetPolicyWeekdaysSun => 'Paz';

  @override
  String get fleetPolicyWindowErrorsClock =>
      'SS:DD biçimini kullanın (00:00–24:00).';

  @override
  String get fleetPolicyWindowErrorsEqual =>
      'Başlangıç ve bitiş farklı olmalıdır.';

  @override
  String get fleetPolicySave => 'Politikayı kaydet';

  @override
  String get fleetPolicyDefault => 'Varsayılan politika (henüz kaydedilmedi)';

  @override
  String fleetPolicyUpdatedBy(String email) {
    return 'Son değiştiren: $email';
  }

  @override
  String get fleetPolicyPhpTitle => 'PHP agent';

  @override
  String get fleetPolicyPhpDescription =>
      'Infra agent, PHP çalıştıran sunuculara (PHP-FPM, Apache mod_php, CLI) PHP agent\'ı kurar, günceller ve kaldırır. Paketle veya elle yapılmış kurulumlara hiç dokunulmaz.';

  @override
  String get fleetPolicyPhpMode => 'PHP agent modu';

  @override
  String get fleetPolicyPhpModesOff => 'Kapalı';

  @override
  String get fleetPolicyPhpModesManual => 'Elle';

  @override
  String get fleetPolicyPhpModesAuto => 'Otomatik';

  @override
  String get fleetPolicyPhpModeHelpOff =>
      'openlog\'un yaptığı kurulumlar kaldırılır.';

  @override
  String get fleetPolicyPhpModeHelpManual =>
      'Yalnızca PHP çalışma ortamlarını raporla.';

  @override
  String get fleetPolicyPhpModeHelpAuto =>
      'Desteklenen PHP bulunan sunuculara yukarıdaki dalgalarla kurulur.';

  @override
  String get fleetPolicyPhpVersion => 'PHP agent sürümü';

  @override
  String get fleetPolicyPhpVersionHelp =>
      'agent = her sunucunun infra agent sürümü, ya da 0.9.1 gibi bir sürüm.';

  @override
  String get fleetPolicyPhpVersionError =>
      'agent ya da 0.9.1 gibi bir sürüm girin.';

  @override
  String get fleetPolicyPhpReload => 'Değişiklikten sonra';

  @override
  String get fleetPolicyPhpReloadsNone =>
      'Yeniden yükleme yok (PHP-FPM bir sonraki reload\'da yükler)';

  @override
  String get fleetPolicyPhpReloadsGraceful =>
      'PHP-FPM ve Apache\'yi nazikçe yeniden yükle';

  @override
  String get fleetPolicyPhpExcludeBins => 'Hariç tutulan PHP ikilileri';

  @override
  String get fleetPolicyPhpExcludeBinsHelp =>
      'Her satıra bir glob, örn. /usr/bin/php7.4. Bu ikililer hiç etkinleştirilmez.';

  @override
  String get fleetPolicyPhpExcludeBinsError => 'En fazla 50 glob.';

  @override
  String get fleetPolicyJavaTitle => 'Java agent';

  @override
  String get fleetPolicyJavaDescription =>
      'Infra agent, -javaagent:/opt/openlog/openlog-javaagent.jar ile başlatılan uygulamalar için /opt/openlog/openlog-javaagent.jar dosyasını güncel tutar. Çalışan uygulamalar yeniden başlatılana kadar kendi sürümlerini korur; oraya elle kopyalanmış bir jar\'a hiç dokunulmaz.';

  @override
  String get fleetPolicyJavaMode => 'Java agent modu';

  @override
  String get fleetPolicyJavaModesOff => 'Kapalı';

  @override
  String get fleetPolicyJavaModesManual => 'Elle';

  @override
  String get fleetPolicyJavaModesAuto => 'Otomatik';

  @override
  String get fleetPolicyJavaModeHelpOff =>
      'Hiçbir uygulama kullanmadığında yönetilen jar kaldırılır.';

  @override
  String get fleetPolicyJavaModeHelpManual => 'Yalnızca JVM\'leri raporla.';

  @override
  String get fleetPolicyJavaModeHelpAuto =>
      'Jar yukarıdaki dalgalarla kurulur ve güncellenir.';

  @override
  String get fleetPolicyJavaVersion => 'Java agent sürümü';

  @override
  String get fleetPolicyJavaVersionHelp =>
      'agent = her sunucunun infra agent sürümü, ya da 0.9.1 gibi bir sürüm (daha eski bir sürüm geri döndürür).';

  @override
  String get fleetPolicyJavaVersionError =>
      'agent ya da 0.9.1 gibi bir sürüm girin.';

  @override
  String get fleetForbidden =>
      'Agent\'ları yönetmek için yönetici olmanız gerekir.';

  @override
  String get integConfigure => 'Yapılandır';

  @override
  String get integPasswordsIdentityOff =>
      'Parolalı ayarlar bu sunucuya gönderilmiyor: sunucu kimliği kapalı. Bir yönetici web konsolundaki Agent\'lar sayfasında gözlem moduna alabilir.';

  @override
  String get integPasswordsNoKey =>
      'Parolalı ayarlar bu sunucuya gönderilmiyor: agent\'ı imza atmıyor. Agent\'ı güncelleyin ya da config.yaml içindeki host.identity: off satırını kaldırın.';

  @override
  String get integPasswordsNotApproved =>
      'Parolalı ayarlar bu sunucuya henüz gönderilmiyor. Bir yönetici web konsolunda, sunucunun Genel bakış sekmesinde onaylamalı.';

  @override
  String get integApplySent =>
      'Değişiklik gönderildi; agent bir sonraki eşleşmede alacak.';

  @override
  String get integApplyAwaiting => 'Agent ayarı aldı, sonucu bekleniyor.';

  @override
  String get integRemoteOff =>
      'Bu agent\'ta uzaktan yapılandırma kapalı; buradan kaydedilen ayar uygulanmaz.';

  @override
  String get integAllHosts => 'Tüm sunucular';

  @override
  String get integCollectAny => 'Metrikleri topla';

  @override
  String get integDeleteBody =>
      'Agent keşfettiği değerlere döner ve saklanan parola silinir.';

  @override
  String get integDeleteTitle => 'Ayar silinsin mi?';

  @override
  String get integMatchContainer => 'Container';

  @override
  String get integMatchEndpoint => 'Keşfedilen adres';

  @override
  String get integMatchHint => 'Tüm örnekler için hepsini boş bırakın.';

  @override
  String get integMatchInstance => 'Örnek';

  @override
  String get integMatchPort => 'Port';

  @override
  String get integMatchTitle => 'Yalnızca şunlar için';

  @override
  String get integPanelConfigClearPassword => 'Kayıtlı parolayı sil';

  @override
  String get integPanelConfigDatabase => 'Veritabanı';

  @override
  String get integPanelConfigDatabasePlaceholder => 'postgres';

  @override
  String get integPanelConfigEnabled => 'Bu örnekten metrik topla';

  @override
  String get integPanelConfigEndpoint => 'Uç nokta';

  @override
  String get integPanelConfigEndpointHelp =>
      'host:port veya unix:/yol. Boş bırakırsanız keşfedilen uç nokta kullanılır.';

  @override
  String get integPanelConfigEndpointHelpMssql =>
      'SQL Server\'ın host:port adresi; uzak bir sunucu da olabilir. Boş bırakırsanız keşfedilen uç nokta kullanılır.';

  @override
  String get integPanelConfigEndpointHelpNginx =>
      'stub_status sayfasının URL\'si. Boş bırakırsanız agent kendisi bulur.';

  @override
  String get integPanelConfigErrorsHostPort =>
      'host:port veya unix:/mutlak/yol girin.';

  @override
  String get integPanelConfigErrorsUrl =>
      'http:// veya https:// ile başlayan bir URL girin.';

  @override
  String integPanelConfigHostToggle(String name) {
    return 'Bu sunucuda $name metriklerini topla';
  }

  @override
  String integPanelConfigHostToggleHelp(String name, String host) {
    return 'Kapatırsanız $host üzerindeki tüm $name örnekleri için entegrasyon devre dışı kalır.';
  }

  @override
  String integPanelConfigIntro(String host) {
    return 'Kaydedilen ayarlar $host üzerindeki agent\'a bir sonraki bağlantısında (birkaç dakika içinde) gönderilir. SSH veya yeniden başlatma gerekmez.';
  }

  @override
  String get integPanelConfigNoKey =>
      'Sunucuda OPENLOG_SECRETS_KEY tanımlı değil; parola kaydedilemez.';

  @override
  String get integPanelConfigNoSettings =>
      'Yapılandırma gerekmez: bu entegrasyonun ayarı yok. Sorun sürerse servisi ve agent logunu kontrol edin.';

  @override
  String get integPanelConfigPassword => 'Parola';

  @override
  String get integPanelConfigPasswordAgain =>
      'Adres değişti. Parolayı yeniden girin: kayıtlı parola yeni bir yere gönderilmez.';

  @override
  String get integPanelConfigPasswordSet =>
      'Kayıtlı bir parola var. Korumak için boş bırakın.';

  @override
  String get integPanelConfigReadOnly =>
      'Entegrasyon ayarlarını yalnızca yöneticiler ve sahipler değiştirebilir.';

  @override
  String get integPanelConfigSave => 'Kaydet ve agent\'a gönder';

  @override
  String get integPanelConfigUsername => 'Kullanıcı adı';

  @override
  String integPanelManualIntro(String path, String host) {
    return 'Alternatif olarak $host üzerindeki $path dosyasına şunu ekleyip agent\'ı yeniden başlatın:';
  }

  @override
  String get integPanelManualTitle => 'Elle yapılandırma (config.yaml)';

  @override
  String get integSettingHost => 'Kapsam';

  @override
  String get integSettingIntegration => 'Entegrasyon';

  @override
  String get integSettingTitle => 'Entegrasyon ayarı';

  @override
  String get integSettingsEmpty =>
      'Henüz ayar yok: agent\'lar keşfettiklerini kullanır.';

  @override
  String get integSettingsHint =>
      'Tüm sunucular için olan ayar varsayılandır. Sunucuya özel olan ondan sonra uygulanır ve en özel olan geçerli olur.';

  @override
  String get integSettingsNew => 'Yeni ayar';

  @override
  String get integSettingsOpenHint =>
      'Tüm sunucular ya da tek bir sunucu için adresler ve kimlik bilgileri.';

  @override
  String get integSettingsTitle => 'Entegrasyon ayarları';

  @override
  String integrationConflict(String message) {
    return 'Bu kapsam için zaten bir ayar var: $message';
  }

  @override
  String storageShedOn(int start, int stop) {
    return 'Yer açmak için eski veri siliniyor: %$start üstünde başlar, %$stop altında durur.';
  }

  @override
  String get storageShedOff => 'Yer açmak için veri silinmiyor.';

  @override
  String storageConfiguredBy(String who, String when) {
    return 'Seviyeleri $who ayarladı ($when).';
  }

  @override
  String get storageLevelsOnWeb => 'Seviyeler webde değiştirilir.';

  @override
  String get diskRemoteNote =>
      'Yalnızca yerel diskler ölçülür. Nesne depolama ve önündeki önbellek yer tutucu bir boyut bildirir; oradaki yüzde hiçbir şey ifade etmez.';

  @override
  String get diskSettingsWarnPercent => 'Uyarı seviyesi';

  @override
  String get diskSettingsHighPercent => 'Kritik seviye';

  @override
  String get diskSettingsHysteresis => 'Geri dönüş payı';

  @override
  String get diskSourcesDefault => 'Yerleşik';

  @override
  String get diskSourcesConfigured => 'Burada ayarlandı';

  @override
  String diskBuiltIn(String value) {
    return 'Yerleşik: $value';
  }

  @override
  String get diskUseDefault => 'Yerleşik';

  @override
  String get diskSave => 'Kaydet';

  @override
  String get diskReset => 'Yerleşik seviyelere dön';

  @override
  String diskSaved(String seconds) {
    return 'Kaydedildi. $seconds sn içinde, bir sonraki kontrolde uygulanır.';
  }

  @override
  String get diskInvalid => 'Tam sayı girin.';

  @override
  String get diskOrder => 'Uyarı seviyesi kritik seviyenin altında kalmalı.';

  @override
  String get diskAlertsTitle => 'Bildirim seviyeleri';

  @override
  String get diskAlertsDescription =>
      'Bir diskin ne zaman dolmakta ya da kritik sayılacağı. Bunlar hiçbir şey silmez.';

  @override
  String get diskShedTitle => 'Otomatik silme';

  @override
  String get diskShedDescription =>
      'Disk buna rağmen dolarsa openlog\'un neyden vazgeçeceği.';

  @override
  String get diskShedWarning =>
      'Bu, telemetriyi kalıcı olarak siler ve geri alınamaz. Saklama süresi veriyi sabit bir gün sayısı kadar tutar; trafik büyüdüğünde diskin dolmasını engelleyemez. Bu açıkken openlog, yerin tükenmesi yerine en eski günden vazgeçer.';

  @override
  String get diskShedEnable =>
      'Disk aşağıdaki seviyeyi geçtiğinde en eski günü sil';

  @override
  String get diskShedCurrentlyOff => 'şu an kapalı';

  @override
  String get diskShedSettingsShedStartPercent => 'Silmeye başlama';

  @override
  String get diskShedSettingsShedStopPercent => 'Silmeyi bırakma';

  @override
  String get diskShedSettingsShedMinPartitions =>
      'Tablo başına her zaman korunan gün';

  @override
  String get diskShedSettingsShedMaxDropsPerRun =>
      'Kontrol başına en çok silinen gün';

  @override
  String get diskShedStopOrder =>
      'Silmenin bırakıldığı seviye, başladığı seviyenin altında olmalı.';

  @override
  String diskShedBelowHigh(String high) {
    return 'Silme, kritik seviyenin (%$high) altında başlayamaz: disk hâlâ sağlıklı olarak bildirilirken veri kaybolmamalı.';
  }

  @override
  String get diskShedOrderTitle => 'Sırayla nelerden vazgeçilir:';

  @override
  String get diskShedOrderProfiles => 'Profiller';

  @override
  String get diskShedOrderExemplars => 'Metrik exemplar\'ları';

  @override
  String get diskShedOrderTraces =>
      'Trace\'ler: span\'ler ve trace indeksi birlikte';

  @override
  String get diskShedOrderSessionSamples => 'Veritabanı oturum örnekleri';

  @override
  String get diskShedOrderLogs => 'Loglar';

  @override
  String get diskShedOrderQueryStats =>
      'Veritabanı sorgu istatistikleri ve planları';

  @override
  String get diskShedOrderRawMetrics => 'Ham metrikler';

  @override
  String get diskShedNever =>
      'Asla silinmeyenler: dakikalık metrik özeti, kullanım ve faturalama, APM özetleri, ve tüm envanter, uyarı ve güvenlik tabloları.';

  @override
  String get diskHint =>
      'Bir disk seviyeye ulaştığında bir kez bildirilir; geri dönüş payı kadar altına düşmeden tekrar bildirilmez. Saklama süresi sinyal bazında ayarlanır ve verinin ne kadar eskiyeceğini sınırlar, ne kadar yer kaplayacağını değil.';

  @override
  String get diskChange => 'Seviyeleri değiştir';

  @override
  String get diskResetBody =>
      'Bütün seviyeler yerleşik değerine döner ve otomatik silme kapanır.';

  @override
  String get diskShedConfirmTitle => 'openlog telemetri silebilsin mi?';

  @override
  String get savedViewNothingToApply =>
      'Bu görünümde bu ekranın uygulayabileceği bir koşul yok.';

  @override
  String get rangeTitle => 'Zaman aralığı';

  @override
  String get range15m => 'Son 15 dakika';

  @override
  String get range1h => 'Son 1 saat';

  @override
  String get range6h => 'Son 6 saat';

  @override
  String get range24h => 'Son 24 saat';

  @override
  String get range7d => 'Son 7 gün';

  @override
  String get rangeCustom => 'Özel aralık';

  @override
  String get rangeFrom => 'Başlangıç';

  @override
  String get rangeTo => 'Bitiş';

  @override
  String get rangeInvalid => 'Başlangıç bitişten önce olmalı.';

  @override
  String get rangeApply => 'Uygula';

  @override
  String get range15mShort => '15 dk';

  @override
  String get range1hShort => '1 sa';

  @override
  String get range6hShort => '6 sa';

  @override
  String get range24hShort => '24 sa';

  @override
  String get range7dShort => '7 g';

  @override
  String get refreshNow => 'Şimdi yenile';

  @override
  String get refreshAuto => 'Otomatik yenileme';

  @override
  String get refreshAutoFixedWindow =>
      'Sabit aralıkta otomatik yenileme kapalı';

  @override
  String get refreshOff => 'Kapalı';

  @override
  String get logDetailTitle => 'Log ayrıntıları';

  @override
  String get logDetailFields => 'Alanlar';

  @override
  String get logDetailJson => 'JSON';

  @override
  String get logDetailSearch => 'Alanları filtrele…';

  @override
  String get logDetailNoFields => 'Eşleşen alan yok';

  @override
  String get logDetailBody => 'Mesaj';

  @override
  String get logDetailFilterIn => 'Bu değere göre filtrele';

  @override
  String get logDetailFilterOut => 'Bu değeri hariç tut';

  @override
  String get logDetailCopy => 'Değeri kopyala';

  @override
  String get logDetailCopied => 'Kopyalandı';

  @override
  String get logDetailCopyBody => 'Mesajı kopyala';

  @override
  String get logDetailCopyJson => 'Kaydı kopyala';

  @override
  String logDetailFilterAdded(String label) {
    return 'Koşul eklendi: $label';
  }

  @override
  String get logDetailValueTooLong =>
      '1024 bayttan uzun bir değer filtrede kullanılamaz.';

  @override
  String get logOpenTrace => 'İzi aç';

  @override
  String get logOpenSpan => 'Span\'i aç';

  @override
  String get logsNoSeverity => 'önem yok';

  @override
  String get logColumns => 'Sütunlar';

  @override
  String get logColumnsPick => 'Sütun ekle veya kaldır';

  @override
  String get logColumnsReset => 'Sıfırla';

  @override
  String get logColumnsApply => 'Uygula';

  @override
  String get logOrderNewest => 'En yeni';

  @override
  String get logOrderOldest => 'En eski';

  @override
  String get logDetailAddColumn => 'Sütun olarak ekle';

  @override
  String get logDetailRemoveColumn => 'Sütunu kaldır';

  @override
  String logDetailColumnAdded(String key) {
    return 'Sütun eklendi: $key';
  }

  @override
  String logDetailColumnRemoved(String key) {
    return 'Sütun kaldırıldı: $key';
  }

  @override
  String get traceSpanFromLog => 'logun span\'i';

  @override
  String logDetailPosition(int index, int total) {
    return '$index / $total';
  }

  @override
  String get logDetailPrev => 'Önceki kayıt';

  @override
  String get logDetailNext => 'Sonraki kayıt';

  @override
  String get rumTabOverview => 'Genel bakış';

  @override
  String get rumTabPages => 'Sayfalar';

  @override
  String get rumTabSessions => 'Oturumlar';

  @override
  String get rumTabReleases => 'Sürümler';

  @override
  String get rumTabFunnel => 'Huni';

  @override
  String get rumTabCrashes => 'Çökmeler';

  @override
  String get rumTabAnalytics => 'Analitik';

  @override
  String get rumServerTooOld =>
      'Bu sunucudaki openlog bunun için fazla eski. Burada görmek için sunucuyu güncelleyin.';

  @override
  String get rumCrashesEmpty =>
      'Bu aralıkta çökme yok. Çökme yakalama SDK\'larda varsayılan olarak kapalıdır.';

  @override
  String rumCrashesSummary(String sessions, String version, String when) {
    return '$sessions oturum · son sürüm $version · $when';
  }

  @override
  String get rumCrashesStack => 'Yığın';

  @override
  String rumCrashesMissingSymbols(String what) {
    return 'Sembolü yüklenmemiş: $what';
  }

  @override
  String get rumCrashKindUncaught => 'Yakalanmamış istisna';

  @override
  String get rumCrashKindSignal => 'Sinyal';

  @override
  String get rumCrashKindAnr => 'Yanıt vermiyor';

  @override
  String get rumCrashKindOom => 'Bellek yetersiz';

  @override
  String get rumSortApp => 'Uygulama';

  @override
  String get rumSortEnvironment => 'Ortam';

  @override
  String get rumSortLastSeen => 'Son görülme';

  @override
  String get rumSortFirstSeen => 'İlk görülme';

  @override
  String get rumSortVersion => 'Sürüm';

  @override
  String get rumSortCrashFree => 'Çökmesiz';

  @override
  String get rumReleaseNoVersions => 'Bu aralıkta oturum taşıyan sürüm yok.';

  @override
  String get rumReleaseNoDeployments => 'Bu aralıkta deploy görülmedi.';

  @override
  String get rumReleaseNoCrashCapture => 'Bu sürüm çökmeleri raporlayamıyor.';

  @override
  String get analyticsPeriodLabel => 'Dönem';

  @override
  String analyticsLastDays(int days) {
    return 'Son $days gün';
  }

  @override
  String analyticsComparedWith(String from, String to) {
    return '$from – $to ile karşılaştırılıyor. Tamamlanmış günler, UTC.';
  }

  @override
  String get analyticsPreviousPartial =>
      'Bu uygulamanın önceki dönemin başından verisi yok, yani artış yalnızca o zamandan beri veri göndermeye başlamasından kaynaklanıyor olabilir.';

  @override
  String get analyticsNoChange => 'Değişim yok';

  @override
  String get analyticsFromNothing => '(yeni)';

  @override
  String get analyticsNewUsers => 'Yeni kullanıcı';

  @override
  String get analyticsAvgDailyUsers => 'Günlük ortalama kullanıcı';

  @override
  String get analyticsPageViews => 'Sayfa görüntüleme';

  @override
  String get analyticsDau => 'DAU';

  @override
  String get analyticsWau => 'WAU';

  @override
  String get analyticsMau => 'MAU';

  @override
  String get analyticsStickiness => 'DAU / MAU';

  @override
  String get analyticsActivityChart => 'Aktif kullanıcılar';

  @override
  String get analyticsRetention => 'Elde tutma';

  @override
  String get analyticsCohort => 'İlk görülme';

  @override
  String get analyticsSize => 'Kişi';

  @override
  String get analyticsGrainLabel => 'Dönem';

  @override
  String get analyticsGrainDay => 'Gün';

  @override
  String get analyticsGrainWeek => 'Hafta';

  @override
  String get analyticsGrainMonth => 'Ay';

  @override
  String analyticsPeriodDay(int n) {
    return '$n. gün';
  }

  @override
  String analyticsPeriodWeek(int n) {
    return '$n. hafta';
  }

  @override
  String analyticsPeriodMonth(int n) {
    return '$n. ay';
  }

  @override
  String get analyticsEvents => 'Olaylar';

  @override
  String get analyticsEventName => 'Olay';

  @override
  String get analyticsCount => 'Adet';

  @override
  String get analyticsSessions => 'Oturum';

  @override
  String get analyticsUsers => 'Kullanıcı';

  @override
  String get analyticsAcquisition => 'Trafik kaynakları';

  @override
  String get analyticsBy => 'Kırılım';

  @override
  String get analyticsAudience => 'Kitle';

  @override
  String get analyticsAudienceCountry => 'Ülke';

  @override
  String get analyticsAudienceDevice => 'Cihaz türü';

  @override
  String get analyticsAudienceModel => 'Cihaz modeli';

  @override
  String get analyticsAudienceOs => 'İşletim sistemi';

  @override
  String get analyticsAudienceBrowser => 'Tarayıcı';

  @override
  String get analyticsAudienceVersion => 'Uygulama sürümü';

  @override
  String get analyticsUnknown => '(bilinmiyor)';

  @override
  String get analyticsNoCountry =>
      'Bu sunucu henüz ülke kaydetmiyor. OPENLOG_RUM_GEOIP_DB veya OPENLOG_RUM_GEO_HEADER ayarlayın: ürün analitiği kılavuzuna bakın.';

  @override
  String get analyticsSourceReferrer => 'Yönlendiren';

  @override
  String get analyticsSourceSource => 'Kaynak';

  @override
  String get analyticsSourceMedium => 'Ortam';

  @override
  String get analyticsSourceCampaign => 'Kampanya';

  @override
  String get analyticsDirect => '(doğrudan)';

  @override
  String get analyticsNoRows => 'Son 30 günde kayıt yok.';

  @override
  String get analyticsSamplingChanged =>
      'Bu aralıkta anahtarın örnekleme oranı değişti; düşüşün bir kısmı ürünü değil örneklemi terk eden kişilerden kaynaklanıyor.';

  @override
  String get analyticsNotCollecting =>
      'Bu uygulama için ziyaretçi tanınmıyor. Ayarlar → Tarayıcı anahtarları altında anahtarının Analitik ayarını \"Ziyaretçiler\" yapın ve bunu destekleyen bir SDK sürümü kullanın.';

  @override
  String get rumPagesEmpty => 'Bu aralıkta sayfa görüntüleme yok.';

  @override
  String get rumPageViews => 'Görüntüleme';

  @override
  String get rumPageMax => 'En yavaş';

  @override
  String get rumPageTtfb => 'TTFB';

  @override
  String get rumPageSort => 'Sıralama';

  @override
  String get rumPageSortViews => 'En çok görüntülenen';

  @override
  String get rumPageSortSlowest => 'En çok süre harcayan';

  @override
  String get rumPageSortAvg => 'Ortalamada en yavaş';

  @override
  String get rumPageTitle => 'Sayfa';

  @override
  String get rumPageLoad => 'Yükleme süresi';

  @override
  String get rumPageVitals => 'Bu sayfanın Core Web Vitals değerleri';

  @override
  String rumVitalThresholds(String good, String poor) {
    return 'İyi ≤ $good · kötü > $poor';
  }

  @override
  String rumVitalHeadroom(String amount) {
    return 'Eşiğe $amount var';
  }

  @override
  String rumVitalOver(String amount) {
    return 'Eşiği $amount aşıyor';
  }

  @override
  String rumVitalCount(int count) {
    return '$count ölçüm';
  }

  @override
  String get rumSessionsEmpty => 'Bu aralıkta oturum yok.';

  @override
  String get rumSessionTitle => 'Oturum';

  @override
  String get rumSessionStarted => 'Başlangıç';

  @override
  String get rumSessionDuration => 'Süre';

  @override
  String get rumSessionPageViews => 'Sayfa görüntüleme';

  @override
  String get rumSessionEntry => 'Giriş rotası';

  @override
  String get rumSessionExit => 'Çıkış rotası';

  @override
  String get rumSessionDevice => 'Cihaz';

  @override
  String get rumSessionUser => 'Kullanıcı';

  @override
  String get rumSessionCountry => 'Ülke';

  @override
  String get rumSessionTimeline => 'Zaman çizelgesi';

  @override
  String get rumSessionTimelineEmpty =>
      'Bu oturumun olayları 7 günlük trace saklama süresiyle birlikte silindi; özeti ve trace bağlantısı duruyor.';

  @override
  String get rumSessionOpenTrace => 'Oturumun en yeni trace\'ini aç';

  @override
  String get rumEventPageView => 'sayfa';

  @override
  String get rumEventVital => 'vital';

  @override
  String get rumEventError => 'hata';

  @override
  String get rumEventResource => 'kaynak';

  @override
  String get rumReleasesEmpty => 'Bu aralıkta sürüm ya da deploy yok.';

  @override
  String get rumReleaseVersions => 'Sürümler';

  @override
  String get rumReleaseDeployments => 'Deploy\'lar';

  @override
  String get rumReleaseCrashFree => 'Hatasız';

  @override
  String get rumReleaseSessions => 'Oturum';

  @override
  String get rumReleaseErrorSessions => 'Hatalı';

  @override
  String get rumReleaseNoSessions => 'oturum yok';

  @override
  String get rumReleaseNoVersion => '(sürümsüz)';

  @override
  String get rumReleaseInitial => 'ilk';

  @override
  String get rumReleaseRollback => 'geri alma';

  @override
  String get rumReleaseRetention =>
      'Deploy\'lar 30 güne kadar geriye gider, oturumlar 7 günlük trace saklamasında durur: daha eski bir sürüm oturumsuz görünür.';

  @override
  String get rumFunnelSteps => 'Adımlar (sırayla, virgülle)';

  @override
  String get rumFunnelHint =>
      'Adımlar uygulamanızın kendi gönderdiği özel olaylardır. 2 ile 6 arası adım, beklendikleri sırayla.';

  @override
  String get rumFunnelWindow => 'Süre';

  @override
  String get rumFunnelApply => 'Uygula';

  @override
  String get rumFunnelNeedSteps => 'Huniyi görmek için en az iki adım yazın.';

  @override
  String rumFunnelSessions(String count) {
    return '$count oturum';
  }

  @override
  String rumFunnelDropped(int share) {
    return '%$share kayıp';
  }

  @override
  String rumFunnelCompletion(int share, String count, String window) {
    return 'İlk adımı yapan $count oturumun %$share kadarı $window içinde sonuncuya ulaştı.';
  }

  @override
  String get updateMsgModeOff =>
      'güncellemeler kapalı (OPENLOG_UPDATER_MODE=off)';

  @override
  String get updateMsgUpdateAvailable =>
      '%channel% kanalında %version% sürümü var';

  @override
  String get updateMsgUpdateAvailableNotify =>
      '%channel% kanalında %version% sürümü var (notify modu: hiçbir şey kurulmaz)';

  @override
  String get updateMsgWaitingForWindow =>
      '%version% sürümünü kurmak için bakım penceresi bekleniyor';

  @override
  String get updateMsgUpdated => '%from% → %to% güncellendi';

  @override
  String get updateMsgRolledBack =>
      '%to% güncellemesi başarısız oldu, %from% sürümüne geri dönüldü';

  @override
  String get updateMsgRollbackFailed =>
      '%to% güncellemesi başarısız oldu, %from% sürümüne geri dönüş de başarısız: elle müdahale gerekiyor';

  @override
  String get updateMsgFailedBeforeChange =>
      '%to% güncellemesi servislere dokunulmadan önce başarısız oldu';

  @override
  String get updateMsgUpToDateNewest =>
      '%channel% kanalındaki en yeni sürüm zaten %version%';

  @override
  String get updateMsgUpToDateNoEligible =>
      '%version% sürümünden yeni, kurulabilir bir sürüm yok: %details%';

  @override
  String get updateMsgRequestModeOff =>
      'güncellemeler kapalı (OPENLOG_UPDATER_MODE=off)';

  @override
  String get updateMsgRequestNotInstallable =>
      '%version% kurulamıyor: %reason%';

  @override
  String get updateMsgRequestTargetChanged =>
      'kurulacak sürüm artık %version%, istenen %requested% değil: yeniden kontrol edip yeni sürümü onaylayın';

  @override
  String get updateMsgRequestOutsideWindow =>
      'bakım penceresinin dışındayız: şimdi güncellemek için pencere dışında kurmayı onaylayın';

  @override
  String get updateMsgRequestInterrupted =>
      'yarıda kaldı: openlog-updater istek işlenirken yeniden başladı';

  @override
  String get updateMsgRequestExpired =>
      'openlog-updater 15 dakika içinde almadı (istek destekleyen bir updater çalışıyor mu?)';

  @override
  String get updateFixRun => 'openlog\'un çalıştığı sunucuda şunu çalıştırın:';

  @override
  String get updateFixKeeps =>
      'Ayarlarınız, parolalarınız ve verileriniz olduğu gibi kalır. Compose dosyaları en yeni sürümünkilerle değiştirilir.';

  @override
  String get updateFixRestarts =>
      'Tanımı değişen container\'lar yeniden oluşturulur. Birkaç dakika (yavaş diskte daha uzun) openlog cevap vermeyebilir; agent\'lar topladıklarını saklar ve sonra gönderir.';

  @override
  String updateFixRestartsSome(String services) {
    return 'Şu container\'lar yeniden oluşturulur: $services. Birkaç dakika (yavaş diskte daha uzun) openlog cevap vermez; agent\'lar topladıklarını saklar ve sonra gönderir.';
  }

  @override
  String get updateFixOtherDirectory =>
      'openlog /opt/openlog-server içinde değilse komutun sonuna \"-s -- --dir KURULUM_KLASORU\" ekleyin.';

  @override
  String get updateFixInDirectory =>
      'Komutu docker-compose.yml dosyasının bulunduğu klasörde çalıştırın.';

  @override
  String get updateFixGone => 'Bu uyarı bir sonraki denetimde kaybolur.';

  @override
  String get updateMsgComposeOutdated =>
      'compose dosyaları (%files_version%) çalışan sürümden (%running_version%) eski: o günden beri eklenen ayarlar ve volume\'lar container\'lara ulaşmıyor';

  @override
  String get updateMsgComposeOutdatedBundle =>
      'compose dosyaları (%files_version%) çalışan sürümden (%running_version%) eski: o günden beri eklenen ayarlar ve volume\'lar container\'lara ulaşmıyor';

  @override
  String get updateMsgComposeChangesPending =>
      '%version% compose dosyaları %services% için değişiklik içeriyor (volume, port, limit, bağlanan dosyalar) ve çalışan container\'larda bu henüz yok. Otomatik modda güncelleyici bunu, kendisi hariç, bakım penceresinde uygular';

  @override
  String get updateMsgComposeApplyFailed =>
      '%version% compose dosyaları %services% için değişiklik içeriyor. Bunlar uygulanamadı ve önceki compose dosyaları geri geldi: %reason%';

  @override
  String get updateMsgUpdaterOutdated =>
      'openlog-updater %updater_version% çalışan sürümden (%running_version%) eski: container\'ı yeniden oluşturulmadan iyileştirmeleri geçerli olmaz';

  @override
  String get updateMsgUpdaterOutdatedBundle =>
      'openlog-updater %updater_version% çalışan sürümden (%running_version%) eski: yeniden oluşturmak için install-server.sh betiğini çalıştırın';

  @override
  String get updateMsgUpdaterOutdatedKubernetes =>
      'openlog-updater CronJob\'ı (%updater_version%) çalışan sürümden (%running_version%) eski: Helm sürümünü image.tag=%running_version% ile yükseltin';

  @override
  String get updateMsgUpdaterSelfUpdateFailed =>
      'openlog-updater kendini %version% ile değiştiremedi ve önceki sürümüyle çalışmaya devam ediyor: %reason%';

  @override
  String get settingsTabVersion => 'Sürüm';

  @override
  String get versionRunning => 'Çalışan';

  @override
  String get versionBuilt => 'derleme';

  @override
  String get versionCheck => 'Güncelleme kontrolü';

  @override
  String get versionCheckEnabled => 'açık';

  @override
  String get versionCheckDisabled => 'kapalı';

  @override
  String get versionCheckFailed => 'başarısız';

  @override
  String get versionLatest => 'Son sürüm';

  @override
  String get versionUpToDate => 'Güncel';

  @override
  String get versionChecked => 'kontrol';

  @override
  String get versionUpdater => 'Güncelleyici';

  @override
  String get versionNoUpdater => 'Bu kuruluma bildiren bir güncelleyici yok.';

  @override
  String get versionMode => 'mod';

  @override
  String get versionTarget => 'hedef';

  @override
  String get versionSteps => 'Adımlar';

  @override
  String get versionFinished => 'bitti';

  @override
  String versionFrom(String version) {
    return '$version sürümünden';
  }

  @override
  String get versionWindow => 'Bakım penceresi';

  @override
  String get versionWindowAnyTime => 'her zaman';

  @override
  String get versionWindowOpen => 'şu an açık';

  @override
  String get versionWindowNext => 'sıradaki açılış';

  @override
  String get versionRequest => 'Son istek';

  @override
  String versionRequestApply(String version) {
    return '$version kur';
  }

  @override
  String get versionRequestCheck => 'kontrol';

  @override
  String versionRequestedBy(String email) {
    return '$email istedi';
  }

  @override
  String get versionCheckNow => 'Şimdi kontrol et';

  @override
  String get versionUpdateNow => 'Şimdi güncelle';

  @override
  String versionConfirmTitle(String version) {
    return '$version kurulsun mu?';
  }

  @override
  String get versionConfirmBody =>
      'Güncelleyici yedek alır, imajları çeker ve container\'ları yeniden oluşturur. Bu sırada API kısa süre erişilemez.';

  @override
  String get versionIgnoreWindow => 'Bakım penceresinin dışında kur';

  @override
  String get versionConfirm => 'Kur';

  @override
  String get versionQueued =>
      'İstek sıraya alındı; güncelleyicinin durumundan izleyin.';

  @override
  String get updateForbidden => 'Rolünüz güncelleme istemeye izin vermiyor.';

  @override
  String get updateStateOff => 'Kapalı';

  @override
  String get updateStateError => 'Hata';

  @override
  String get updateStateUpToDate => 'Güncel';

  @override
  String get updateStateAvailable => 'Güncelleme var';

  @override
  String get updateStateWaitingForWindow => 'Bakım penceresi bekleniyor';

  @override
  String get updateStateUpdating => 'Güncelleniyor';

  @override
  String get updateStateSucceeded => 'Başarılı';

  @override
  String get updateStateFailed => 'Başarısız';

  @override
  String get updateStateRolledBack => 'Geri dönüldü';

  @override
  String get updateStateRollbackFailed => 'Geri dönüş başarısız';

  @override
  String get updateStepSelfUpdate => 'Güncelleyicinin kendini güncellemesi';

  @override
  String get updateStepBackup => 'Yedekleme';

  @override
  String get updateStepPull => 'İmaj indirme';

  @override
  String get updateStepComposeBundle => 'Compose dosyaları';

  @override
  String get updateStepMigrate => 'Migration';

  @override
  String get updateStepRecreate => 'Yeniden oluşturma';

  @override
  String get updateStepRollout => 'Rollout';

  @override
  String get updateStepHealth => 'Sağlık kontrolü';

  @override
  String get updateStepRollback => 'Geri dönüş';

  @override
  String get updateStepCleanup => 'Temizlik';

  @override
  String get updateStepFollowers => 'Yardımcılar';

  @override
  String get updateStepContractMigrate => 'Contract migration';

  @override
  String get updateStepComposeApply => 'Compose değişikliklerini uygulama';

  @override
  String get versionRequestPending => 'Sırada';

  @override
  String get versionRequestExpired => 'Süresi doldu';

  @override
  String get rumSessionsNote =>
      'Bir oturum bir ziyaret, bir kişi değil: kimliği rastgele, sekmeye özel ve sekmeyle birlikte sona eriyor.';

  @override
  String get limitsTitle => 'Sorgu limitleri';

  @override
  String get limitsDescription =>
      'Bu organizasyonun her sorgusuna ve alarm değerlendirmesine uygulanan ClickHouse limitleri. Limiti aşan sorgular herkesi yavaşlatmak yerine anlaşılır bir hatayla sonlanır.';

  @override
  String get limitsSettingsMaxMemoryUsage => 'Sorgu başına bellek';

  @override
  String get limitsSettingsMaxRowsToRead => 'Sorgu başına okunan satır';

  @override
  String get limitsSettingsMaxBytesToRead => 'Sorgu başına okunan bayt';

  @override
  String get limitsSourcesDefault => 'Sunucu varsayılanı';

  @override
  String get limitsSourcesPlan => 'Plan';

  @override
  String get limitsSourcesOrganization => 'Organizasyon';

  @override
  String get limitsSourcesEnvironment => 'Sunucu geçersiz kılması';

  @override
  String limitsLayers(String defaults, String plan) {
    return 'Sunucu varsayılanı $defaults · plan $plan';
  }

  @override
  String get limitsUnlimited => 'Sınırsız';

  @override
  String get limitsInherit => 'Devral (boş)';

  @override
  String get limitsSave => 'Limitleri kaydet';

  @override
  String get limitsReset => 'Plan ve sunucu varsayılanlarını kullan';

  @override
  String limitsSaved(String seconds) {
    return 'Kaydedildi. Tüm sunucular $seconds sn içinde uygular.';
  }

  @override
  String get limitsInvalid =>
      '0 veya daha büyük tam sayılar girin (bayt veya satır) ya da devralmak için alanı boş bırakın.';

  @override
  String get limitsReadOnly =>
      'Bu limitleri yalnızca organizasyon sahipleri (SaaS modunda openlog operatörleri) değiştirebilir.';

  @override
  String get limitsEnvironmentNote =>
      'Sunucu yapılandırması (OPENLOG_QUERY_TENANT_LIMITS) bu organizasyonun limitlerini geçersiz kılıyor; kaldırılana kadar buradaki değişikliklerin etkisi olmaz.';

  @override
  String get limitsHint =>
      'Sıra: sunucu varsayılanı < plan < organizasyon < sunucu geçersiz kılması. 0, openlog\'un limiti ayarlamadığı anlamına gelir.';

  @override
  String get limitsChange => 'Limitleri değiştir';

  @override
  String get limitsResetBody => 'Bu organizasyonun limitleri kaldırılır.';

  @override
  String get planTitle => 'Plan ataması (operatör)';

  @override
  String get planDescription =>
      'openlog operatörlerine (OPENLOG_SUPERADMIN_EMAILS) görünür. Organizasyona plan ve organizasyona özel limitler atar; değişiklik denetim kaydına yazılır.';

  @override
  String get planPlan => 'Plan';

  @override
  String get planNote => 'Not';

  @override
  String get planOverrides => 'Özel limitler (JSON)';

  @override
  String get planSave => 'Planı kaydet';

  @override
  String get planSaved => 'Plan kaydedildi.';

  @override
  String get planInvalidJson => 'Özel limitler bir JSON nesnesi olmalı.';

  @override
  String get planOverridesHint =>
      'İçinde olmayan değer plandaki gibi kalır. Adlar plandakiyle aynıdır: hosts, users, ingest_gb_month, retention_days.';

  @override
  String get planAssign => 'Plan ataması';

  @override
  String get planDefault => 'varsayılan';

  @override
  String planUpdatedBy(String who, String when) {
    return 'Son değiştiren: $who, $when';
  }

  @override
  String get usageExportCsv => 'CSV dışa aktar';

  @override
  String get usageExportJson => 'JSON dışa aktar';

  @override
  String get usageQueryCpu => 'Sorgu CPU süresi';

  @override
  String get usageExportTitle => 'Dışa aktar';

  @override
  String get saasSuspended =>
      'Bu organizasyon askıya alındı: salt okunur ve yeni veriler reddediliyor. Giriş yapıp verilerinizi dışa aktarabilirsiniz. openlog desteğiyle iletişime geçin.';

  @override
  String saasTrial(String plan, String date) {
    return '$plan deneme süreniz $date bitiyor.';
  }

  @override
  String get usageDailyTitle => 'Gün gün';

  @override
  String get usageDailyEmpty => 'Bu dönemde henüz kullanım kaydı yok.';

  @override
  String get usageDailyPeak => 'en yoğun gün';

  @override
  String get usageDailyAverage => 'günlük ortalama';

  @override
  String get usageTopTitle => 'En çok depolayan';

  @override
  String get usageTopByService => 'Servisler';

  @override
  String get usageTopByHost => 'Sunucular';

  @override
  String get usageTopEmpty => 'Bu dönemde depolanan bir şey yok.';

  @override
  String get usageQuotaTitle => 'Kota';

  @override
  String get usageQuotaBlocked => 'Veri alımı durduruldu: kota doldu.';

  @override
  String usageQuotaEvaluated(String when) {
    return '$when değerlendirildi';
  }

  @override
  String get usageQuotaNotEvaluated => 'Henüz değerlendirilmedi.';

  @override
  String get usageLimitsTitle => 'Sorgu limitleri';

  @override
  String get usageLimitsMemory => 'Sorgu başına bellek';

  @override
  String get usageLimitsRows => 'Okunan satır';

  @override
  String get usageLimitsBytes => 'Okunan bayt';

  @override
  String get usageLimitsSeconds => 'Saniye';

  @override
  String get usageLimitsResult => 'Sonuç satırı';

  @override
  String get usageLimitsConcurrent => 'Eşzamanlı sorgu';

  @override
  String usageLimitsFrom(String layer) {
    return '$layer katmanından';
  }

  @override
  String get vulnCatalogTitle => 'Zafiyet kataloğu';

  @override
  String get vulnCatalogNever =>
      'Zafiyet beslemesi hiç eşitlenmedi: buradaki boş liste bir şey bulunmadığı değil, hiçbir şeyin kontrol edilmediği anlamına gelir.';

  @override
  String vulnCatalogSynced(String count, int ecosystems, String when) {
    return '$count kayıt, $ecosystems ekosistem · $when eşitlendi';
  }

  @override
  String get vulnCatalogUnavailable => 'Bu kurulum zafiyet kataloğu tutmuyor.';

  @override
  String vulnCatalogSourceError(String source, String error) {
    return '$source: $error';
  }

  @override
  String get settingsTabStatus => 'Durum';

  @override
  String get incidentsIncidentStatusInvestigating => 'İnceleniyor';

  @override
  String get incidentsIncidentStatusIdentified => 'Neden belirlendi';

  @override
  String get incidentsIncidentStatusMonitoring => 'İzleniyor';

  @override
  String get incidentsIncidentStatusResolved => 'Çözüldü';

  @override
  String get incidentsIncidentStatusScheduled => 'Planlandı';

  @override
  String get incidentsIncidentStatusInProgress => 'Sürüyor';

  @override
  String get incidentsIncidentStatusCompleted => 'Tamamlandı';

  @override
  String get incidentsImpactNone => 'Etki yok';

  @override
  String get incidentsImpactMinor => 'Düşük etki';

  @override
  String get incidentsImpactMajor => 'Yüksek etki';

  @override
  String get incidentsImpactCritical => 'Kritik etki';

  @override
  String get incidentsKindIncident => 'Olay';

  @override
  String get incidentsKindMaintenance => 'Bakım';

  @override
  String get incidentsAdminTitle => 'Durum sayfası olayları';

  @override
  String get incidentsAdminDescription =>
      'Genel durum sayfasında olay ve bakım pencerelerini yayınlayın. Bileşen sağlığı ve erişilebilirlik otomatik denetimlerden gelir.';

  @override
  String get incidentsFieldKind => 'Tür';

  @override
  String get incidentsFieldTitle => 'Başlık';

  @override
  String get incidentsFieldStatus => 'Durum';

  @override
  String get incidentsFieldImpact => 'Etki';

  @override
  String get incidentsFieldComponents => 'Etkilenen bileşenler';

  @override
  String get incidentsFieldMessage => 'Mesaj';

  @override
  String get incidentsCreate => 'Yayınla';

  @override
  String get incidentsPostUpdate => 'Güncelleme ekle';

  @override
  String get incidentsDelete => 'Sil';

  @override
  String get incidentsEmpty => 'Henüz olay veya bakım penceresi yok.';

  @override
  String get incidentsFieldStart => 'Başlangıç';

  @override
  String get incidentsFieldEnd => 'Bitiş (bakım)';

  @override
  String get incidentsNow => 'Şimdi';

  @override
  String get incidentsNoEnd => 'Girilmedi';

  @override
  String get incidentsNew => 'Yeni olay ya da bakım';

  @override
  String get incidentsManage => 'Olayları yönet';

  @override
  String get incidentsDeleteBody =>
      'Bütün güncellemeleriyle birlikte genel durum sayfasından kalkar.';

  @override
  String get incidentsClear => 'Temizle';

  @override
  String get orgDelTitle => 'Organizasyon silme';

  @override
  String get orgDelDescription =>
      'Organizasyonu geçici olarak siler: üyeler erişimini, lisans anahtarları geçerliliğini hemen kaybeder; bekleme süresi bitince tüm veriler kalıcı olarak silinir. Kurulum denetim kaydına yazılır.';

  @override
  String get orgDelSchedule => 'Silme planla';

  @override
  String orgDelWarning(String name) {
    return '$name bekleme süresinden sonra kalıcı olarak silinecek. Sahipler e-postayla bilgilendirilir.';
  }

  @override
  String get orgDelImmediate => 'Hemen sil (bekleme süresini atla)';

  @override
  String get orgDelImmediateWarning =>
      'Silme işi bir sonraki çalışmasında başlar; başladıktan sonra silme iptal edilemez.';

  @override
  String orgDelConfirmTenant(String tenant) {
    return 'Onaylamak için kiracı kimliğini ($tenant) yazın';
  }

  @override
  String get orgDelConfirmSchedule => 'Silmeyi planla';

  @override
  String get orgDelConfirmImmediate => 'Hemen sil';

  @override
  String get orgDelScheduled => 'Silinmek üzere planlandı; kalıcı silme zamanı';

  @override
  String get orgDelDeleting => 'Bekleme süresi bittiği için silme sürüyor';

  @override
  String get orgDelInitiator => 'İsteyen';

  @override
  String get orgDelInitiatorsOwner => 'Sahip';

  @override
  String get orgDelInitiatorsOperator => 'Operatör';

  @override
  String get orgDelInitiatorsSelf => 'Hesap sahibi';

  @override
  String get orgDelRequested => 'İstenme zamanı';

  @override
  String get orgDelReasonLabel => 'Gerekçe';

  @override
  String get orgDelLastError => 'Son hata';

  @override
  String get orgDelCancel => 'Silmeyi iptal et';

  @override
  String get orgDelConfirmCancel => 'İptali onayla';

  @override
  String get orgDelNotCancellable => 'Silme başladı ve artık iptal edilemez.';

  @override
  String get orgDelHistory => 'Önceki silme istekleri';

  @override
  String get orgDelStatusScheduled => 'Planlandı';

  @override
  String get orgDelStatusCancelled => 'İptal edildi';

  @override
  String get orgDelStatusDeleting => 'Siliniyor';

  @override
  String get orgDelStatusCompleted => 'Tamamlandı';

  @override
  String get orgDelCertificates => 'Silme sertifikaları';

  @override
  String get orgDelNoCertificates => 'Bu kiracı için silme sertifikası yok.';

  @override
  String get orgDelVerified => 'doğrulandı';

  @override
  String get orgDelUnverified => 'doğrulanmadı';

  @override
  String orgDelRows(String postgres, String clickhouse) {
    return '$postgres PostgreSQL satırı · $clickhouse ClickHouse satırı';
  }

  @override
  String get orgDelReason => 'Gerekçe (organizasyonun denetim kaydına yazılır)';

  @override
  String get orgDelReasonShort => 'En az 3 karakter.';

  @override
  String get statusOverall => 'Genel';

  @override
  String get statusComponents => 'Bileşenler';

  @override
  String get statusIncidents => 'Olaylar';

  @override
  String get statusMaintenance => 'Bakım';

  @override
  String get statusNoIncidents => 'Kayıtlı geçmişte olay yok.';

  @override
  String statusUptime(String value) {
    return '90 günde %$value';
  }

  @override
  String statusCheckedAt(String when) {
    return '$when kontrol edildi';
  }

  @override
  String get statusUnavailable => 'Bu kurulum durum sayfası yayımlamıyor.';

  @override
  String get statusOperational => 'Çalışıyor';

  @override
  String get statusDegraded => 'Yavaş';

  @override
  String get statusPartial => 'Kısmi kesinti';

  @override
  String get statusMajor => 'Büyük kesinti';

  @override
  String get statusUnknown => 'Bilinmiyor';

  @override
  String get statusComponentIngest => 'Veri alımı';

  @override
  String get statusComponentQueryApi => 'Sorgu API\'si';

  @override
  String get statusComponentAlerting => 'Alarmlar';

  @override
  String get statusComponentProcessing => 'İşleme';

  @override
  String get dashboardsAddWidget => 'Widget ekle';

  @override
  String get dashboardsColumnsActions => 'İşlemler';

  @override
  String get dashboardsColumnsName => 'Ad';

  @override
  String get dashboardsColumnsOwner => 'Oluşturan';

  @override
  String get dashboardsColumnsUpdated => 'Güncellendi';

  @override
  String get dashboardsColumnsVisibility => 'Görünürlük';

  @override
  String get dashboardsColumnsWidgets => 'İçerik';

  @override
  String get dashboardsConflict =>
      'Bu pano bu arada değiştirildi. En son sürümü görmek için yeniden yükleyin (son değişikliğiniz atılır).';

  @override
  String get dashboardsCopySuffix => '(kopya)';

  @override
  String get dashboardsCreate => 'Yeni pano';

  @override
  String get dashboardsCreateTitle => 'Yeni pano';

  @override
  String get dashboardsDefaultPage => 'Sayfa 1';

  @override
  String get dashboardsDelete => 'Sil';

  @override
  String get dashboardsDeleteBody =>
      'Widget\'ları, sürümleri, paylaşım bağlantıları ve raporları da silinir. Geri alınamaz.';

  @override
  String dashboardsDeleteTitle(String name) {
    return '$name silinsin mi?';
  }

  @override
  String get dashboardsDoneEditing => 'Bitti';

  @override
  String get dashboardsDuplicate => 'Kopyala';

  @override
  String get dashboardsEdit => 'Düzenle';

  @override
  String get dashboardsEmptyPage => 'Bu sayfada henüz widget yok.';

  @override
  String get dashboardsExport => 'Dışa aktar';

  @override
  String get dashboardsFieldsDescription => 'Açıklama';

  @override
  String get dashboardsFieldsName => 'Ad';

  @override
  String get dashboardsFieldsVisibility => 'Görünürlük';

  @override
  String dashboardsFiltersAdd(String value) {
    return 'Panoyu $value ile filtrele';
  }

  @override
  String get dashboardsFiltersClear => 'Filtreleri temizle';

  @override
  String dashboardsFiltersIgnored(String attributes) {
    return 'Bu widget\'a uygulanmayan filtreler: $attributes';
  }

  @override
  String dashboardsFiltersRemove(String attribute, String value) {
    return '$attribute = $value filtresini kaldır';
  }

  @override
  String get dashboardsHistoryChanges => 'Bu sürümdeki değişiklikler';

  @override
  String dashboardsHistoryConfirmRestore(int version) {
    return '$version. sürümü yeni sürüm olarak kaydet';
  }

  @override
  String get dashboardsHistoryCurrent => 'Güncel';

  @override
  String get dashboardsHistoryDiffDescription => 'Açıklama değişti';

  @override
  String get dashboardsHistoryDiffName => 'Ad değişti';

  @override
  String get dashboardsHistoryDiffNone => 'Fark yok.';

  @override
  String dashboardsHistoryDiffPagesAdded(String names) {
    return 'Eklenen sayfalar: $names';
  }

  @override
  String dashboardsHistoryDiffPagesRemoved(String names) {
    return 'Kaldırılan sayfalar: $names';
  }

  @override
  String dashboardsHistoryDiffPagesRenamed(String names) {
    return 'Yeniden adlandırılan sayfalar: $names';
  }

  @override
  String get dashboardsHistoryDiffVariables => 'Değişkenler değişti';

  @override
  String get dashboardsHistoryDiffVisibility => 'Görünürlük değişti';

  @override
  String dashboardsHistoryDiffWidgetChanged(String name, String fields) {
    return '$name değişti: $fields';
  }

  @override
  String dashboardsHistoryDiffWidgetsAdded(int count, String names) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count widget eklendi: $names',
      one: '$count widget eklendi: $names',
    );
    return '$_temp0';
  }

  @override
  String dashboardsHistoryDiffWidgetsRemoved(int count, String names) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count widget kaldırıldı: $names',
      one: '$count widget kaldırıldı: $names',
    );
    return '$_temp0';
  }

  @override
  String get dashboardsHistoryFieldsLayout => 'konum veya boyut';

  @override
  String get dashboardsHistoryFieldsMarkdown => 'metin';

  @override
  String get dashboardsHistoryFieldsOptions => 'seçenekler';

  @override
  String get dashboardsHistoryFieldsPage => 'sayfa';

  @override
  String get dashboardsHistoryFieldsQuery => 'sorgu';

  @override
  String get dashboardsHistoryFieldsThresholds => 'eşikler';

  @override
  String get dashboardsHistoryFieldsTitle => 'başlık';

  @override
  String get dashboardsHistoryFieldsUnit => 'birim';

  @override
  String get dashboardsHistoryFieldsVisualization => 'görselleştirme';

  @override
  String get dashboardsHistoryFirstVersion =>
      'Saklanan en eski sürüm bu: karşılaştırılacak önceki sürüm yok.';

  @override
  String dashboardsHistoryHint(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other:
          '$count kayıtlı sürüm (son 50 sürüm saklanır). Neyin değiştiğini görmek için bir sürüm seçin.',
      one:
          '$count kayıtlı sürüm (son 50 sürüm saklanır). Neyin değiştiğini görmek için bir sürüm seçin.',
    );
    return '$_temp0';
  }

  @override
  String get dashboardsHistoryRestore => 'Bu sürümü geri yükle';

  @override
  String get dashboardsHistoryRestoreAction => 'Geri yükle';

  @override
  String get dashboardsHistoryRestoreEffect =>
      'Geri yüklemek güncel panoyu şöyle değiştirir:';

  @override
  String dashboardsHistoryRestoredFrom(int version) {
    return '$version. sürümden geri yüklendi';
  }

  @override
  String get dashboardsHistoryTitle => 'Sürüm geçmişi';

  @override
  String get dashboardsHistoryUnknownAuthor => 'bilinmeyen kullanıcı';

  @override
  String dashboardsHistoryVersion(int version) {
    return 'Sürüm $version';
  }

  @override
  String get dashboardsImport => 'İçe aktar';

  @override
  String get dashboardsImportErrorsFormat =>
      'Bu bir openlog pano dışa aktarımı değil.';

  @override
  String get dashboardsImportErrorsJson => 'Bu geçerli bir JSON değil.';

  @override
  String get dashboardsImportFile => 'Dosya';

  @override
  String get dashboardsImportHint =>
      'Dışa aktarılmış bir panoyu (JSON) yapıştırın ya da bir dosya seçin.';

  @override
  String get dashboardsImportJson => 'Pano JSON\'u';

  @override
  String get dashboardsImportTitle => 'Panoyu içe aktar';

  @override
  String get dashboardsImportTooLarge => 'Bu dosya 4 MB\'tan büyük.';

  @override
  String get dashboardsNoMatches => 'Aramayla eşleşen pano yok.';

  @override
  String get dashboardsPhoneEditHint =>
      'Oklar okuma sırasını değiştirir; \"Boyut\" web\'deki genişlik ve yüksekliği. Değişiklikler otomatik kaydedilir.';

  @override
  String get dashboardsReload => 'Yeniden yükle';

  @override
  String get dashboardsReportsCreate => 'Yeni rapor';

  @override
  String get dashboardsReportsDaily => 'Günlük';

  @override
  String get dashboardsReportsDelete => 'Sil';

  @override
  String get dashboardsReportsDeleteBody => 'Artık gönderilmez. Geri alınamaz.';

  @override
  String dashboardsReportsDeleteTitle(String name) {
    return '$name raporu silinsin mi?';
  }

  @override
  String get dashboardsReportsDomains => 'İzin verilen rapor alan adları';

  @override
  String get dashboardsReportsDomainsHint =>
      'Raporlar bu alan adlarındaki adreslere de gönderilebilir (listeyi yöneticiler ve sahipler değiştirir).';

  @override
  String get dashboardsReportsEdit => 'Düzenle';

  @override
  String get dashboardsReportsEditTitle => 'Raporu düzenle';

  @override
  String get dashboardsReportsEnabled => 'Bu raporu gönder';

  @override
  String get dashboardsReportsFrequency => 'Sıklık';

  @override
  String get dashboardsReportsHint =>
      'Bu panonun e-posta özetleri: widget değerleri tablo olarak ve panoya bağlantı. Grafikler dahil değildir.';

  @override
  String get dashboardsReportsLanguage => 'Dil';

  @override
  String get dashboardsReportsLockVariables =>
      'Geçerli değişken seçimlerini kullan';

  @override
  String get dashboardsReportsName => 'Ad';

  @override
  String dashboardsReportsNext(String time) {
    return 'sonraki $time';
  }

  @override
  String get dashboardsReportsNone => 'Henüz zamanlanmış rapor yok.';

  @override
  String get dashboardsReportsPaused => 'Duraklatıldı';

  @override
  String get dashboardsReportsRange => 'Veri aralığı';

  @override
  String dashboardsReportsRangeOf(String range) {
    return 'son $range';
  }

  @override
  String get dashboardsReportsRecipients => 'Alıcılar';

  @override
  String get dashboardsReportsRecipientsHint =>
      'Organizasyon üyeleri veya izin verilen rapor alan adlarındaki adresler, virgülle ayrılmış.';

  @override
  String get dashboardsReportsRecipientsPrivate =>
      'Özel bir panonun raporu yalnızca oluşturana gönderilebilir.';

  @override
  String get dashboardsReportsSave => 'Raporu kaydet';

  @override
  String get dashboardsReportsSaveDomains => 'Alan adlarını kaydet';

  @override
  String dashboardsReportsScheduleDaily(String time, String timezone) {
    return 'Her gün $time ($timezone)';
  }

  @override
  String dashboardsReportsScheduleWeekly(
    String day,
    String time,
    String timezone,
  ) {
    return 'Her $day $time ($timezone)';
  }

  @override
  String get dashboardsReportsStatusFailed => 'Başarısız';

  @override
  String get dashboardsReportsStatusPartial => 'Kısmen gönderildi';

  @override
  String get dashboardsReportsStatusRunning => 'Gönderiliyor';

  @override
  String get dashboardsReportsStatusSent => 'Gönderildi';

  @override
  String get dashboardsReportsStatusSkipped => 'Atlandı';

  @override
  String get dashboardsReportsTime => 'Saat';

  @override
  String get dashboardsReportsTimezone => 'Saat dilimi';

  @override
  String get dashboardsReportsTitle => 'Zamanlanmış raporlar';

  @override
  String get dashboardsReportsWeekday => 'Gün';

  @override
  String get dashboardsReportsWeekly => 'Haftalık';

  @override
  String get dashboardsSaving => 'Kaydediliyor…';

  @override
  String get dashboardsSettingsAddPage => 'Sayfa ekle';

  @override
  String dashboardsSettingsMoveDown(String name) {
    return '$name sayfasını aşağı taşı';
  }

  @override
  String dashboardsSettingsMoveUp(String name) {
    return '$name sayfasını yukarı taşı';
  }

  @override
  String dashboardsSettingsNewPage(int n) {
    return 'Sayfa $n';
  }

  @override
  String dashboardsSettingsPageName(int n) {
    return '$n. sayfanın adı';
  }

  @override
  String dashboardsSettingsPageWidgets(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count widget (sayfayla birlikte silinir)',
      one: '$count widget (sayfayla birlikte silinir)',
    );
    return '$_temp0';
  }

  @override
  String get dashboardsSettingsPages => 'Sayfalar';

  @override
  String dashboardsSettingsRemovePage(String name) {
    return '$name sayfasını kaldır';
  }

  @override
  String get dashboardsSettingsSave => 'Ayarları kaydet';

  @override
  String get dashboardsSettingsTitle => 'Pano ayarları';

  @override
  String get dashboardsShareAskAdmin => 'Bir yönetici veya sahip açabilir.';

  @override
  String get dashboardsShareCopyOnce =>
      'Bağlantıyı şimdi kopyalayın: yalnızca bir kez gösterilir.';

  @override
  String get dashboardsShareCreate => 'Yeni paylaşım bağlantısı';

  @override
  String get dashboardsShareCreateButton => 'Bağlantı oluştur';

  @override
  String get dashboardsShareCreated => 'Paylaşım bağlantısı';

  @override
  String dashboardsShareDays(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count gün',
      one: '$count gün',
    );
    return '$_temp0';
  }

  @override
  String get dashboardsShareDisable =>
      'Organizasyonda paylaşım bağlantılarını kapat';

  @override
  String get dashboardsShareDisableAction => 'Kapat';

  @override
  String get dashboardsShareDisableHint =>
      'Kapatmak organizasyonun tüm paylaşım bağlantılarını hemen durdurur. Süresi dolmamış veya iptal edilmemiş bağlantılar yeniden açıldığında tekrar çalışır.';

  @override
  String get dashboardsShareDisabled =>
      'Bu organizasyonda paylaşım bağlantıları kapalı.';

  @override
  String get dashboardsShareEnable => 'Paylaşım bağlantılarını aç';

  @override
  String dashboardsShareExpires(String time) {
    return 'bitiş $time';
  }

  @override
  String get dashboardsShareExpiry => 'Geçerlilik süresi';

  @override
  String get dashboardsShareHint =>
      'Bağlantıya sahip herkesin oturum açmadan açabileceği salt okunur bağlantılar. Widget sorguları organizasyonunuzun verisinde, onun limitleriyle çalışır.';

  @override
  String get dashboardsShareLabel => 'Etiket';

  @override
  String get dashboardsShareLabelPlaceholder => 'ör. Ofis TV\'si';

  @override
  String dashboardsShareLastUsed(String time) {
    return 'son kullanım $time';
  }

  @override
  String get dashboardsShareLinks => 'Bağlantılar';

  @override
  String dashboardsShareLockedVariables(String variables) {
    return 'Kilitli değişkenler: $variables';
  }

  @override
  String get dashboardsShareModeFixed => 'Sabit (geçerli aralık)';

  @override
  String get dashboardsShareModeRelative => 'Göreli (zamanla ilerler)';

  @override
  String get dashboardsShareNeverUsed => 'hiç kullanılmadı';

  @override
  String get dashboardsShareNoVariables =>
      'Kilitli değişken değeri yok (Tümü).';

  @override
  String get dashboardsShareNone => 'Henüz paylaşım bağlantısı yok.';

  @override
  String get dashboardsShareRange => 'Zaman aralığı';

  @override
  String dashboardsShareRangeFixed(String from, String to) {
    return '$from – $to';
  }

  @override
  String dashboardsShareRangeRelative(String range) {
    return 'Son $range';
  }

  @override
  String get dashboardsShareRelativeRange => 'Göreli aralık';

  @override
  String get dashboardsShareRevoke => 'İptal et';

  @override
  String get dashboardsShareRevokeBody =>
      'Bağlantı hemen çalışmaz olur, şu an açık olanlarda da. Geri alınamaz.';

  @override
  String dashboardsShareRevokeNamed(String name) {
    return '$name bağlantısını iptal et';
  }

  @override
  String get dashboardsShareStatusActive => 'Etkin';

  @override
  String get dashboardsShareStatusExpired => 'Süresi doldu';

  @override
  String get dashboardsShareStatusRevoked => 'İptal edildi';

  @override
  String get dashboardsShareTitle => 'Paylaşım bağlantıları';

  @override
  String get dashboardsShareUnnamed => 'Adsız bağlantı';

  @override
  String get dashboardsSharedAll => 'Tümü';

  @override
  String dashboardsSizeColumns(int columns) {
    return '12 sütunun $columns tanesi';
  }

  @override
  String get dashboardsSizeFull => 'Tam genişlik';

  @override
  String get dashboardsSizeHalf => 'Yarım';

  @override
  String get dashboardsSizeHeight => 'Web\'de yükseklik';

  @override
  String get dashboardsSizeHint =>
      'Telefon her widget\'ı tek sütunda gösterir. Yer açmak gerekirse altındaki widget aşağı kayar.';

  @override
  String get dashboardsSizeQuarter => 'Dörtte bir';

  @override
  String dashboardsSizeRows(int count) {
    return '$count satır';
  }

  @override
  String get dashboardsSizeSave => 'Boyutu uygula';

  @override
  String get dashboardsSizeThird => 'Üçte bir';

  @override
  String get dashboardsSizeThreeQuarters => 'Dörtte üç';

  @override
  String get dashboardsSizeTitle => 'Boyut';

  @override
  String get dashboardsSizeTwoThirds => 'Üçte iki';

  @override
  String get dashboardsSizeWidth => 'Web\'de genişlik';

  @override
  String get dashboardsUnavailable =>
      'Panolar bu sunucuda kullanılamıyor (OPENLOG_AUTH_MODE=postgres gerekir).';

  @override
  String get dashboardsUnitsAuto => 'Otomatik';

  @override
  String get dashboardsUnitsBytes => 'Bayt';

  @override
  String get dashboardsUnitsBytesPerSec => 'Saniyede bayt';

  @override
  String get dashboardsUnitsMs => 'Milisaniye';

  @override
  String get dashboardsUnitsNumber => 'Sayı';

  @override
  String get dashboardsUnitsPercent => 'Yüzde (0–1)';

  @override
  String get dashboardsUnitsS => 'Saniye';

  @override
  String get dashboardsValidationName => 'Bir ad girin (1–200 karakter).';

  @override
  String get dashboardsValidationPageName => 'Bir sayfa adı girin.';

  @override
  String get dashboardsValidationVariableDuplicate =>
      'Değişken adları benzersiz olmalı.';

  @override
  String get dashboardsValidationVariableName =>
      'Harf, rakam ve _ kullanın; rakamla başlamasın.';

  @override
  String get dashboardsVariablesAdd => 'Değişken ekle';

  @override
  String get dashboardsVariablesDefault => 'Varsayılan (virgülle ayrılmış)';

  @override
  String dashboardsVariablesHint(String syntax, String example) {
    return 'Widget sorgularında bir değişkeni $syntax biçiminde kullanın, örneğin $example.';
  }

  @override
  String get dashboardsVariablesIncludeAll => '“Tümü” seçeneğini sun';

  @override
  String get dashboardsVariablesLabel => 'Etiket';

  @override
  String get dashboardsVariablesMulti => 'Birden fazla değere izin ver';

  @override
  String get dashboardsVariablesName => 'Ad';

  @override
  String get dashboardsVariablesQuery => 'Değer sorgusu';

  @override
  String dashboardsVariablesRemove(String name) {
    return '$name değişkenini kaldır';
  }

  @override
  String dashboardsVariablesSelected(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count seçili',
      one: '$count seçili',
    );
    return '$_temp0';
  }

  @override
  String get dashboardsVariablesTitle => 'Değişkenler';

  @override
  String get dashboardsVariablesType => 'Tür';

  @override
  String get dashboardsVariablesTypesList => 'Değer listesi';

  @override
  String get dashboardsVariablesTypesQuery => 'Sorgu (ilk FACET değeri)';

  @override
  String get dashboardsVariablesTypesText => 'Serbest metin';

  @override
  String get dashboardsVariablesValue => 'Değer';

  @override
  String get dashboardsVariablesValues => 'Değerler (virgülle ayrılmış)';

  @override
  String get dashboardsVisibilityOrg => 'Organizasyon';

  @override
  String get dashboardsVisibilityPrivate => 'Özel';

  @override
  String get dashboardsVisualizationsArea => 'Alan';

  @override
  String get dashboardsVisualizationsBar => 'Çubuk';

  @override
  String get dashboardsVisualizationsBillboard => 'Büyük sayı';

  @override
  String get dashboardsVisualizationsHeatmap => 'Isı haritası';

  @override
  String get dashboardsVisualizationsLine => 'Çizgi';

  @override
  String get dashboardsVisualizationsMarkdown => 'Metin (Markdown)';

  @override
  String get dashboardsVisualizationsPie => 'Pasta';

  @override
  String get dashboardsVisualizationsTable => 'Tablo';

  @override
  String get dashboardsWidgetAddThreshold => 'Eşik ekle';

  @override
  String get dashboardsWidgetAddTitle => 'Widget ekle';

  @override
  String get dashboardsWidgetDelete => 'Sil';

  @override
  String get dashboardsWidgetDeleteBody =>
      'Sürüm geçmişi panonun önceki halini saklar.';

  @override
  String dashboardsWidgetDeleteTitle(String title) {
    return '$title silinsin mi?';
  }

  @override
  String get dashboardsWidgetDuplicate => 'Kopyala';

  @override
  String get dashboardsWidgetEdit => 'Düzenle';

  @override
  String get dashboardsWidgetEditTitle => 'Widget\'ı düzenle';

  @override
  String get dashboardsWidgetLegend => 'Göstergeyi göster';

  @override
  String get dashboardsWidgetMarkdown => 'Metin (Markdown)';

  @override
  String get dashboardsWidgetMarkdownHint =>
      'Başlıklar (#), **kalın**, *italik*, `kod`, listeler ve http(s) bağlantıları.';

  @override
  String dashboardsWidgetMenu(String title) {
    return '$title için işlemler';
  }

  @override
  String dashboardsWidgetMoveDown(String title) {
    return '$title widget\'ını aşağı taşı';
  }

  @override
  String dashboardsWidgetMoveUp(String title) {
    return '$title widget\'ını yukarı taşı';
  }

  @override
  String get dashboardsWidgetPreview => 'Önizleme';

  @override
  String get dashboardsWidgetQuery => 'Sorgu';

  @override
  String dashboardsWidgetRemoveThreshold(int n) {
    return '$n. eşiği kaldır';
  }

  @override
  String get dashboardsWidgetSave => 'Widget\'ı kaydet';

  @override
  String get dashboardsWidgetStacked => 'Yığılmış';

  @override
  String dashboardsWidgetThresholdSeverity(int n) {
    return '$n. eşik önem derecesi';
  }

  @override
  String dashboardsWidgetThresholdValue(int n) {
    return '$n. eşik değeri';
  }

  @override
  String get dashboardsWidgetThresholds => 'Eşikler';

  @override
  String get dashboardsWidgetThresholdsHint =>
      'Bir eşiğe ulaşan ya da onu aşan değerler vurgulanır; kritik eşik uyarının altındaysa düşük değerler daha kötüdür.';

  @override
  String get dashboardsWidgetTitle => 'Başlık';

  @override
  String get dashboardsWidgetUnit => 'Birim';

  @override
  String get dashboardsWidgetUntitled => 'Başlıksız widget';

  @override
  String get dashboardsWidgetVisualization => 'Görselleştirme';

  @override
  String get explorerOqlUnsupportedKey =>
      'Bir filtre ya da gruplama anahtarının OQL karşılığı yok (ör. zaman damgaları veya JSON gövde alanları)';

  @override
  String get explorerOqlUnsupportedRegex =>
      'Düzenli ifade filtrelerinin OQL karşılığı yok';

  @override
  String get logsExplorerVolumeTitle => 'Log hacmi';

  @override
  String get metricsExplorerOqlUnsupportedAggregation =>
      'Bu toplamanın bu metrik türü için OQL karşılığı yok';

  @override
  String oqlAddToDashboardAdded(String name) {
    return '$name panosuna eklendi.';
  }

  @override
  String get oqlAddToDashboardButton => 'Panoya ekle';

  @override
  String get oqlAddToDashboardDashboard => 'Pano';

  @override
  String get oqlAddToDashboardExisting => 'Mevcut bir pano';

  @override
  String get oqlAddToDashboardNew => 'Yeni bir pano';

  @override
  String get oqlAddToDashboardOpen => 'Panoyu aç';

  @override
  String get oqlAddToDashboardPage => 'Sayfa';

  @override
  String get oqlAddToDashboardSubmit => 'Widget ekle';

  @override
  String get oqlAddToDashboardTarget => 'Nereye eklensin';

  @override
  String get oqlAddToDashboardTitle => 'Panoya ekle';

  @override
  String get oqlResultBucket => 'Aralık';

  @override
  String get oqlResultDelta => 'Değişim';

  @override
  String get oqlResultEmpty => 'Seçili aralıkta bu sorgu için veri yok';

  @override
  String get oqlResultEmptyValue => '(boş)';

  @override
  String get oqlResultOther => 'Diğer';

  @override
  String get oqlResultPrevious => 'önceki';

  @override
  String oqlResultPreviousColumn(String name) {
    return '$name (önceki)';
  }

  @override
  String oqlResultPreviousValue(String value) {
    return 'önceki: $value';
  }

  @override
  String oqlResultShowAll(int count) {
    return 'Tümünü göster ($count)';
  }

  @override
  String get oqlResultThresholdCritical => 'Kritik';

  @override
  String get oqlResultThresholdWarning => 'Uyarı';

  @override
  String get tracesExplorerChartsCount => 'Span sayısı';

  @override
  String get tracesExplorerChartsLatency => 'Span süresi';

  @override
  String get dashboardsFileNotSaved => 'Dosya kaydedilemedi.';

  @override
  String get dashboardSharing => 'Pano paylaşımı';

  @override
  String get dashboardSharingOn => 'Paylaşım bağlantıları açık.';

  @override
  String get dashboardSharingOff => 'Paylaşım bağlantıları kapalı.';

  @override
  String get dashboardReportDomains => 'Rapor alan adları';

  @override
  String get rumFacetDevice => 'Cihaz';

  @override
  String get rumFacetBrowser => 'Tarayıcı';

  @override
  String get rumFacetAllDevices => 'Tüm cihazlar';

  @override
  String get rumFacetAllBrowsers => 'Tüm tarayıcılar';

  @override
  String get rumDeviceDesktop => 'Masaüstü';

  @override
  String get rumDeviceMobile => 'Telefon';

  @override
  String get rumDeviceTablet => 'Tablet';

  @override
  String get rumVitalsNoBrowser =>
      'Vitals değerleri tarayıcıya göre ayrılamıyor: bu özet rota ve cihaz kırılımıyla saklanıyor. Aşağıdakiler seçili cihazın tüm tarayıcılarını kapsıyor.';

  @override
  String get rumUserSessions => 'Bu kullanıcının oturumları';

  @override
  String rumUserFiltered(String id) {
    return '$id kimliğinin oturumları';
  }

  @override
  String get rumUserNone => 'Bu aralıkta bu kimliğe ait oturum yok.';

  @override
  String get rumUserClear => 'Tüm oturumlar';

  @override
  String get listSortAscending => 'Sıralama: artan';

  @override
  String get listSortDescending => 'Sıralama: azalan';

  @override
  String get listLoadMore => 'Daha fazla yükle';

  @override
  String get listLoadMoreRetry => 'Yüklenemedi, yeniden dene';

  @override
  String get rumPageSortTtfb => 'İlk bayta kadar süre';

  @override
  String get rumPageSortRoute => 'Rota';

  @override
  String get hostTabChanges => 'Değişiklikler';

  @override
  String get ruleTypeInventoryChange => 'Envanter değişikliği';

  @override
  String get ruleTypeSuddenChange => 'Ani değişim (otomatik)';

  @override
  String get invContainer => 'Container\'lar';

  @override
  String get infraSortPriority => 'Öncelik';

  @override
  String get infraSortEpss => 'EPSS';

  @override
  String get infraSortTime => 'Zaman';

  @override
  String get infraSortCategory => 'Kategori';

  @override
  String get infraSortItem => 'Öğe';

  @override
  String get changesHint =>
      'Ardışık envanter snapshot\'ları arasındaki farklar, 90 gün saklanır. Yalnızca çalışma durumu olanlar yer almaz; bir paket yükseltmesi tek satırdır.';

  @override
  String get changesEmpty => 'Bu aralıkta değişiklik yok.';

  @override
  String get changesEmptyHint =>
      'Bir sunucunun geçmişi ilk snapshot\'ıyla başlar; yeni bir sunucuda bir şey değişene kadar burası boştur.';

  @override
  String get changeAdded => 'Eklendi';

  @override
  String get changeRemoved => 'Silindi';

  @override
  String get changeChanged => 'Değişti';

  @override
  String get changeDeployment => 'Deploy';

  @override
  String get changesSearch => 'Öğe içerir';

  @override
  String get changesAnyCategory => 'Tüm kategoriler';

  @override
  String get changesAnyKind => 'Tüm değişiklikler';

  @override
  String get changesHidePackages => 'Paket değişikliklerini gizle';

  @override
  String changesLastDays(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Son $count gün',
    );
    return '$_temp0';
  }

  @override
  String changeByPackage(String name) {
    return 'Nedeni: $name paketi';
  }

  @override
  String changeRelated(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Bu yükseltmenin $count parçası daha',
    );
    return '$_temp0';
  }

  @override
  String get vulnPriorityHint =>
      'İlk düzeltilmesi gereken en üsttedir: sahada istismar edilen (CISA KEV), sonra sunucuda çalışan, sonra sunucunun dışına açık port dinleyen, sonra önem derecesi. Eşitlikte 30 gün içinde istismar olasılığı olan EPSS belirler. “Bilinmiyor”, “hayır” demek değildir; ikisinin arasında sıralanır.';

  @override
  String get vulnExploitedYes => 'İstismar ediliyor';

  @override
  String get vulnExploitedNo => 'Bilinen istismar yok';

  @override
  String get vulnExploitedUnknown => 'İstismar: bilinmiyor';

  @override
  String get vulnRansomware => 'Fidye yazılımında kullanılıyor';

  @override
  String get vulnRunningYes => 'Çalışıyor';

  @override
  String get vulnRunningNo => 'Çalışmıyor';

  @override
  String get vulnRunningUnknown => 'Çalışma: bilinmiyor';

  @override
  String get vulnExposedYes => 'Ağa açık';

  @override
  String get vulnExposedNo => 'Ağ portu yok';

  @override
  String get vulnExposedUnknown => 'Ağ portu: bilinmiyor';

  @override
  String get vulnFeedKev => 'İstismar edilenler (KEV)';

  @override
  String get vulnFeedEpss => 'EPSS';

  @override
  String vulnFeedSynced(String name, int count, String when) {
    return '$name: $count kayıt, $when eşitlendi';
  }

  @override
  String vulnFeedNever(String name) {
    return '$name: hiç eşitlenmedi, bu yüzden cevapları bilinmiyor';
  }

  @override
  String vulnFeedFailed(String error) {
    return 'son deneme başarısız: $error';
  }

  @override
  String get navSecurity => 'Güvenlik';

  @override
  String get securityGroupFindings => 'Bulgular';

  @override
  String get securityGroupOverview => 'Genel durum';

  @override
  String get securityGroupWatching => 'İzleme';

  @override
  String get securityGroupRules => 'Kurallar';

  @override
  String get securityTabFindings => 'Bulgular';

  @override
  String get securityTabExceptions => 'Kabul edilen riskler';

  @override
  String get securityTabRules => 'Kurallar';

  @override
  String get securityTabScans => 'Taramalar';

  @override
  String get securityTabBlocks => 'Engelli adresler';

  @override
  String get securityBlocksHint =>
      'Güvenlik duvarınızda engellenen adresler. Engellemek ve engeli yenilemek parolanızı ister.';

  @override
  String get securityBlocksActive => 'Geçerli';

  @override
  String get securityBlocksEnded => 'Geçmiş';

  @override
  String get securityBlocksEmpty => 'Engelli adres yok.';

  @override
  String get securityBlocksEmptyEnded => 'Henüz biten engel yok.';

  @override
  String securityBlockBy(String email) {
    return 'Engelleyen: $email';
  }

  @override
  String securityBlockUntil(String when) {
    return 'Bitiş: $when';
  }

  @override
  String securityBlockEndedOn(String when) {
    return 'Bitti: $when';
  }

  @override
  String get securityUnblock => 'Engeli kaldır';

  @override
  String securityUnblockTitle(String address) {
    return '$address engeli kaldırılsın mı?';
  }

  @override
  String get securityUnblockBody =>
      'Güvenlik duvarı bu adresi yeniden geçirir.';

  @override
  String get securityBlockExpired => 'Süresi doldu';

  @override
  String get securityBlockUnblocked => 'Kaldırıldı';

  @override
  String get securityBlockRenewed => 'Yenilendi';

  @override
  String get securityBlockProtected => 'Artık korunuyor';

  @override
  String get securityBlockPending => 'Engelleniyor';

  @override
  String get securityBlockApplied => 'Engelli';

  @override
  String get securityBlockForeign => 'Orada elle engellenmiş';

  @override
  String get securityBlockGone => 'Güvenlik duvarında silinmiş';

  @override
  String get securityBlockRemoving => 'Kaldırılıyor';

  @override
  String get securityBlockRemoved => 'Kaldırıldı';

  @override
  String get securityBlockAbandoned => 'Orada kaldı';

  @override
  String get securityBlockFeedPending => 'Sonraki çekişi bekliyor';

  @override
  String get securityBlockFeedApplied => 'Çekildi';

  @override
  String get securityBlockFeedRemoving => 'Sonraki çekişe kadar';

  @override
  String get securityHistoryBlocked => 'Adres engellendi';

  @override
  String get securityHistoryUnblocked => 'Adresin engeli kaldırıldı';

  @override
  String get securityHistoryBlockExpired => 'Engelin süresi doldu';

  @override
  String get securityTabCompliance => 'Uyum';

  @override
  String get securityComplianceHint =>
      'openlog\'un her maddede neyi izlediği ve ne bulduğu. Bu bir denetim ya da sertifika değildir: maddeler openlog\'un göremediği süreçleri ve kanıtları da ister.';

  @override
  String securityComplianceListed(int listed, int total) {
    return '$total maddenin $listed tanesi için openlog\'da kontrol var. Diğerleri izlenmiyor.';
  }

  @override
  String securityComplianceUnmapped(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count açık bulgu bu maddelerin hiçbirine girmiyor.',
      one: '1 açık bulgu bu maddelerin hiçbirine girmiyor.',
    );
    return '$_temp0';
  }

  @override
  String get securityComplianceCovered => 'İzleniyor, açık bulgu yok';

  @override
  String securityComplianceOpen(int count) {
    return '$count açık';
  }

  @override
  String securityComplianceAccepted(int count) {
    return '$count kabul edildi';
  }

  @override
  String get securityComplianceNotMonitored => 'İzlenmiyor';

  @override
  String get securityComplianceWatching => 'İzliyor';

  @override
  String get securityComplianceDisabled => 'Kapalı';

  @override
  String get securityComplianceNoData => 'Veri gelmiyor';

  @override
  String get securityComplianceFailing => 'Çalışmıyor';

  @override
  String get securityComplianceOutdated => 'Son sonuç çok eski';

  @override
  String get securitySearch => 'Başlık, öğe, kural veya konu';

  @override
  String get securityEmpty => 'Bu filtrelere uyan bulgu yok.';

  @override
  String get securityNotLoaded => 'Bu yüklenemedi.';

  @override
  String get securityConflict =>
      'Bu arada değişmiş. Güncel halini görmek için yenileyin.';

  @override
  String get securityNotChanged =>
      'Değişiklik yapılmadı: bulgunun durumu artık buna izin vermiyor. Güncel halini görmek için yenileyin.';

  @override
  String securityExpiryLimit(int days) {
    return 'Bitiş ileri bir tarihte ve en çok $days gün sonra olmalı.';
  }

  @override
  String get securityFilters => 'Filtreler';

  @override
  String get securityFiltersApply => 'Uygula';

  @override
  String get securityFiltersReset => 'Sıfırla';

  @override
  String get securityFilterStatus => 'Durum';

  @override
  String get securityFilterSource => 'Kaynak';

  @override
  String get securityFilterKind => 'Tür';

  @override
  String get securityFilterOverdue => 'Yalnızca düzeltme hedefi geçenler';

  @override
  String get securityAll => 'Tümü';

  @override
  String get securityAllStatuses => 'Tüm durumlar';

  @override
  String get securityStatusOpen => 'Açık';

  @override
  String get securityStatusAcknowledged => 'Üstlenildi';

  @override
  String get securityStatusAccepted => 'Risk kabul edildi';

  @override
  String get securityStatusResolved => 'Çözüldü';

  @override
  String get securityKindEvent => 'Olay';

  @override
  String get securityKindState => 'Durum tespiti';

  @override
  String get securitySourceRules => 'Log kuralları';

  @override
  String get securitySourceOpenlog => 'Tarama sağlığı';

  @override
  String get securitySeverityInfo => 'Bilgi';

  @override
  String get securityOverdue => 'Gecikti';

  @override
  String securityOverdueCount(int count) {
    return 'Geciken: $count';
  }

  @override
  String securityMatching(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count bulgu eşleşiyor',
    );
    return '$_temp0';
  }

  @override
  String get securitySortSeverity => 'Önem';

  @override
  String get securitySortLastSeen => 'Son görülme';

  @override
  String get securitySortFirstSeen => 'İlk görülme';

  @override
  String get securitySortDue => 'Düzeltme hedefi';

  @override
  String get securitySortTitle => 'Başlık';

  @override
  String get securitySortSubject => 'Konu';

  @override
  String securitySelected(int count) {
    return '$count seçili';
  }

  @override
  String get securitySelect => 'Bulguyu seç';

  @override
  String securitySelectLimit(int count) {
    return 'Tek seferde en çok $count bulgu değiştirilebilir.';
  }

  @override
  String get securityClearSelection => 'Seçimi temizle';

  @override
  String get securityAcknowledge => 'Üstlen';

  @override
  String get securityResolve => 'Çözüldü yap';

  @override
  String get securityReopen => 'Yeniden aç';

  @override
  String securityBulkResolveTitle(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count bulgu çözüldü yapılsın mı?',
    );
    return '$_temp0';
  }

  @override
  String get securityBulkResolveBody =>
      'Açık listesinden çıkarlar. Yeniden görülen bulgu yeniden açılır.';

  @override
  String securityBulkDone(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count bulgu değişti.',
    );
    return '$_temp0';
  }

  @override
  String securityBulkSkipped(int changed, int skipped) {
    return '$changed bulgu değişti, $skipped bulgu atlandı: durumları bu değişikliğe izin vermiyor veya artık yoklar.';
  }

  @override
  String get securityStale =>
      'Değişikliğiniz kaydedildi. Aşağıdaki geçmiş ve düzeltme hedefi değişiklikten önceye ait.';

  @override
  String get securityAuditNote =>
      'Bir bulguyu açmak denetim kaydına yazılır; bu yüzden sayfa kendiliğinden yenilenmez.';

  @override
  String get securityAssign => 'Ata';

  @override
  String get securityAssignTitle => 'Kime atansın?';

  @override
  String get securityUnassign => 'Hiç kimse';

  @override
  String get securityAddNote => 'Not ekle';

  @override
  String get securityNote => 'Not';

  @override
  String get securitySave => 'Kaydet';

  @override
  String get securityAccept => 'Riski kabul et';

  @override
  String get securityAcceptHint =>
      'Bulgu bitiş tarihine kadar açık listesinden çıkar, sonra yeniden açılır. Süresiz istisna yoktur.';

  @override
  String get securityReason => 'Gerekçe';

  @override
  String get securityOwner => 'Riskin sahibi';

  @override
  String get securityExpiry => 'Kabul süresi';

  @override
  String securityDays(int count) {
    return '$count gün';
  }

  @override
  String get securityPickDate => 'Tarih seç';

  @override
  String securityExpiresOn(String when) {
    return 'Bitiş: $when';
  }

  @override
  String securityEndedOn(String when) {
    return 'Bitti: $when';
  }

  @override
  String get securityEndExpired => 'Süresi doldu';

  @override
  String get securityEndRevoked => 'Geri alındı';

  @override
  String get securityEndReplaced => 'Yenisiyle değiştirildi';

  @override
  String securityOwnerIs(String email) {
    return 'Sahibi: $email';
  }

  @override
  String get securityOwnerGone => 'hesap silinmiş';

  @override
  String get securityRevoke => 'Geri al';

  @override
  String get securityRevokeTitle => 'Bu istisna geri alınsın mı?';

  @override
  String get securityRevokeBody => 'Bulgu hemen yeniden açılır.';

  @override
  String get securityExceptionsActive => 'Yürürlükte';

  @override
  String get securityExceptionsEnded => 'Bitenler';

  @override
  String get securityExceptionsEmpty => 'Burada istisna yok.';

  @override
  String get securityOpenFinding => 'Bulguyu aç';

  @override
  String get securityFinding => 'Bulgu';

  @override
  String get securityOpenHost => 'Sunucuyu aç';

  @override
  String get securitySubject => 'Konu';

  @override
  String get securityItem => 'Öğe';

  @override
  String get securityRule => 'Kural';

  @override
  String get securityScope => 'Kapsam';

  @override
  String get securityAssignee => 'Atanan';

  @override
  String get securityNobody => 'kimse';

  @override
  String get securityOccurrences => 'Görülme sayısı';

  @override
  String get securityReopened => 'Yeniden açılma sayısı';

  @override
  String get securityHostIdentity => 'Sunucu kimliği';

  @override
  String get securityHostVerified => 'doğrulandı';

  @override
  String get securityHostNotVerified => 'doğrulanamadı';

  @override
  String get securityHostNotChecked => 'kontrol edilmedi';

  @override
  String get securityNoTarget => 'yok';

  @override
  String get securityAcknowledgedBy => 'Üstlenen';

  @override
  String get securityResolvedBy => 'Çözülme';

  @override
  String get securityResolvedFixed => 'eksiksiz bir tarama artık görmedi';

  @override
  String get securityDescription => 'Açıklama';

  @override
  String get securityRemediation => 'Ne yapmalı';

  @override
  String get securityReferences => 'Kaynaklar';

  @override
  String get securityEvidence => 'Kanıt';

  @override
  String get securityHistory => 'Geçmiş';

  @override
  String get securityLinkFailed => 'Bağlantı açılamadı.';

  @override
  String get securityByOpenlog => 'openlog';

  @override
  String get securityHistoryOpened => 'Açıldı';

  @override
  String get securityHistoryReopened => 'Yeniden açıldı';

  @override
  String get securityHistoryExpired => 'İstisnanın süresi doldu';

  @override
  String get securityHistoryRevoked => 'İstisna geri alındı';

  @override
  String get securityHistoryAssigned => 'Atama değişti';

  @override
  String get securityHistoryNotified => 'Bildirim gönderildi';

  @override
  String get reviewTitle => 'AI ile inceleme';

  @override
  String get reviewHint =>
      'AI, openlog\'un bu bulgunun çevresinde bildiklerine bakar ve görüş verir. Yalnızca okur, bulguyu hiçbir zaman değiştirmez.';

  @override
  String get reviewOff =>
      'AI ile inceleme kapalı. Bir admin Güvenlik > Ayarlar\'dan açabilir.';

  @override
  String get reviewAsk => 'AI ile incele';

  @override
  String get reviewAgain => 'Yeniden incele';

  @override
  String get reviewQueued => 'Başlamayı bekliyor…';

  @override
  String get reviewFailed => 'İnceleme başarısız oldu.';

  @override
  String get reviewReasons => 'Neden';

  @override
  String get reviewUnsupported => 'dayandığı kontrol yok';

  @override
  String get reviewTodo => 'Yapılacaklar';

  @override
  String get reviewSuggested => 'Sonraki incelemeler için önerilen not';

  @override
  String get reviewAddNote => 'Bu notu ekle';

  @override
  String get reviewKnown => 'İncelemeye verilen bilinen gerçekler';

  @override
  String get reviewByItself => 'Kendiliğinden başladı';

  @override
  String get reviewSomebody => 'bir API anahtarı ya da silinmiş bir hesap';

  @override
  String get reviewShowSent => 'Gönderilen veriyi göster';

  @override
  String get reviewSentGone => 'Gönderilen veri 90 gün saklanır.';

  @override
  String get reviewAutomaticHint =>
      'Karar, bulgunun gittiği kanallara bulgunun ardından tek mesaj olarak gider. PagerDuty ve Opsgenie\'ye gitmez.';

  @override
  String get reviewVerdictAttack => 'Saldırı';

  @override
  String get reviewVerdictSuspicious => 'Şüpheli';

  @override
  String get reviewVerdictLikelyAuthorized => 'Muhtemelen yetkili işlem';

  @override
  String get reviewVerdictFalsePositive => 'Yanlış alarm';

  @override
  String get reviewVerdictUnclear => 'Belirsiz';

  @override
  String get reviewWarningUnsupportedReasons =>
      'Bazı gerekçeler yapılmış bir kontrole dayanmıyor. Güven bu yüzden düşürüldü.';

  @override
  String get reviewWarningHarmlessUnsupported =>
      'AI buna bakmadan zararsız dedi, bu yüzden karar belirsiz.';

  @override
  String get reviewWarningInstructionsInData =>
      'Veride, inceleyene talimat vermeye çalışan bir metin var. Bu saldırının parçası olabilir.';

  @override
  String get reviewWarningMissingData =>
      'Bazı veriler okunamadı, tablo eksik olabilir.';

  @override
  String get reviewWarningLimitReached =>
      'AI, bir incelemenin izin verdiğinden fazlasına bakmak istedi.';

  @override
  String get reviewErrorSwitchedOff => 'İncelemeler kapatıldı.';

  @override
  String get reviewErrorKeyUnreadable =>
      'Kayıtlı API anahtarı okunamıyor. Güvenlik > Ayarlar\'dan yeniden gir.';

  @override
  String get reviewErrorInterrupted =>
      'İnceleme sürerken openlog yeniden başladı. Yeniden iste.';

  @override
  String get reviewErrorAuth =>
      'Anthropic API anahtarını kabul etmiyor. Güvenlik > Ayarlar\'dan geçerli bir anahtar gir.';

  @override
  String get reviewErrorPermission => 'API anahtarının buna yetkisi yok.';

  @override
  String get reviewErrorBilling => 'Anthropic hesabında kredi yok.';

  @override
  String get reviewErrorModel =>
      'Anthropic hesabı bu modeli kullanamıyor. Güvenlik > Ayarlar\'dan başka bir model seç.';

  @override
  String get reviewErrorRejected =>
      'Anthropic isteği reddetti. Veri saklamayan bir hesap her modeli kullanamaz.';

  @override
  String get reviewErrorRateLimited =>
      'Anthropic\'in hız sınırına ulaşıldı. Daha sonra yeniden dene.';

  @override
  String get reviewErrorOverloaded =>
      'Anthropic\'te şu anda sorun var. Daha sonra yeniden dene.';

  @override
  String get reviewErrorNetwork => 'openlog sunucusu Anthropic\'e ulaşamadı.';

  @override
  String get reviewErrorTimeout => 'Zamanında cevap gelmedi.';

  @override
  String get reviewErrorRefused =>
      'Anthropic\'in güvenlik filtresi cevabı durdurdu. Saldırılarla ilgili metinlerde bu olabiliyor.';

  @override
  String get reviewErrorInvalidAnswer => 'Cevap okunamadı.';

  @override
  String get reviewErrorLimit =>
      'Bir incelemenin ya da sorunun kullanabileceğinden fazlası gerekti.';

  @override
  String get reviewErrorInternal =>
      'openlog incelemeyi hazırlayamadı. Nedeni kendi logunda yazıyor.';

  @override
  String get reviewErrorNoReviewer => 'Bağlı bir inceleyici yok.';

  @override
  String get reviewErrorReviewerGone =>
      'İnceleyici çalışırken durdu. Yeniden iste.';

  @override
  String get reviewErrorReviewerBusy =>
      'Sunucu bir saat boyunca çok yoğundu, inceleyici başlamadı.';

  @override
  String get reviewErrorSignedOut =>
      'İnceleyicinin aracında oturum açılmamış. Komut Güvenlik > Ayarlar\'da.';

  @override
  String get reviewErrorToolLimit =>
      'İnceleyicinin aracı kullanım sınırına ulaştı ya da sağlayıcısında sorun var. Daha sonra yeniden dene.';

  @override
  String get reviewErrorToolFailed =>
      'İnceleyicinin aracı hata verdi. Nedeni sunucuda openlog-reviewer\'ın logunda yazıyor.';

  @override
  String get reviewerStateReady => 'Hazır';

  @override
  String get reviewerStateIdle => 'Seçilmeyi bekliyor';

  @override
  String get reviewerStateBusyMachine => 'Sunucunun işi azalana kadar bekliyor';

  @override
  String get reviewerStateNotInstalled => 'Claude Code henüz kurulu değil';

  @override
  String get reviewerStateInstalling => 'Claude Code kuruluyor';

  @override
  String get reviewerStateInstallFailed =>
      'Claude Code kurulamadı. Nedeni sunucuda openlog-reviewer\'ın logunda yazıyor; on dakikada bir yeniden dener.';

  @override
  String get reviewerStateSignedOut => 'Oturum açılmamış';

  @override
  String get reviewerStateToolFailed => 'Araç başlamıyor';

  @override
  String get reviewNoReviewer => 'Şu anda inceleme istenemez.';

  @override
  String get reviewStateOwn =>
      'Açık, openlog\'un sunucusundaki bir inceleyiciyle';

  @override
  String get reviewToolFinding => 'Bulgu';

  @override
  String get reviewToolTimeline => 'Zaman çizelgesi';

  @override
  String get reviewToolSearchLogs => 'Loglar';

  @override
  String get reviewToolSensorEvents => 'Programlar ve bağlantılar';

  @override
  String get reviewToolHostChanges => 'Host\'taki değişiklikler';

  @override
  String get reviewToolSeenElsewhere => 'Diğer host\'larda görülmesi';

  @override
  String get reviewToolEarlierDecisions => 'Önceki kararlar';

  @override
  String get reviewToolOpenlogActivity => 'openlog\'un kendi yaptıkları';

  @override
  String get reviewToolAllowedHere => 'Host\'ta izin verilenler';

  @override
  String reviewUsed(int used, int limit) {
    return 'Son 24 saatte $limit incelemeden $used tanesi kullanıldı';
  }

  @override
  String reviewLimited(int limit) {
    return '24 saatlik $limit inceleme sınırına ulaşıldı.';
  }

  @override
  String reviewRunning(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Verilere bakıyor… $count kontrol yapıldı',
    );
    return '$_temp0';
  }

  @override
  String reviewConfidence(int percent) {
    return 'Güven %$percent';
  }

  @override
  String reviewChecks(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count kontrol yapıldı',
    );
    return '$_temp0';
  }

  @override
  String reviewFromChecks(String list) {
    return '(kontrol $list)';
  }

  @override
  String reviewStated(String verdict, int percent) {
    return 'AI\'ın söylediği: $verdict, %$percent.';
  }

  @override
  String reviewOlder(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Önceki $count inceleme',
    );
    return '$_temp0';
  }

  @override
  String reviewAskedBy(String who) {
    return 'İsteyen: $who';
  }

  @override
  String reviewTokens(String input, String cached, String output) {
    return '$input token okundu ($cached tanesi önbellekten), $output token yazıldı';
  }

  @override
  String get reviewNoteAdded => 'Not eklendi.';

  @override
  String get reviewNoteTitle => 'Bu not eklensin mi?';

  @override
  String reviewStateOn(String model) {
    return 'Açık. Model: $model';
  }

  @override
  String get reviewStateAutomatic =>
      'Kritik ve yüksek olaylar kendiliğinden incelenir.';

  @override
  String get reviewStateManual => 'İnceleme yalnızca biri istediğinde başlar.';

  @override
  String reviewStateConsent(String email) {
    return 'Onaylayan: $email';
  }

  @override
  String get reviewStateWeb =>
      'İncelemeler ve notları Ayarlar sekmesinde ayarlanır.';

  @override
  String get reviewStateQuestions => 'Telegram\'dan gelen sorular cevaplanır.';

  @override
  String get reviewStateNoQuestions =>
      'Telegram\'dan gelen sorular cevaplanmaz.';

  @override
  String get questionsTitle => 'Telegram\'dan sorular';

  @override
  String get questionsHint =>
      '/sor ile AI\'a sorulanlar ve cevapları. 90 gün saklanır.';

  @override
  String get questionsEmpty => 'Henüz kimse bir şey sormadı.';

  @override
  String get questionsFailed => 'Cevap çıkmadı.';

  @override
  String get questionsShow => 'Gönderilen veriyi göster';

  @override
  String get reviewToolQuestion => 'Soru';

  @override
  String get reviewToolListHosts => 'Host\'lar';

  @override
  String get reviewToolSearchFindings => 'Bulgular';

  @override
  String get reviewToolGetFinding => 'Tek bulgu';

  @override
  String get reviewToolLogins => 'Girişler';

  @override
  String get reviewHistoryAsked => 'AI ile inceleme istendi';

  @override
  String get reviewHistoryDone => 'AI ile incelendi';

  @override
  String get reviewHistoryFailed => 'AI ile inceleme başarısız oldu';

  @override
  String get securityRulesHint =>
      'Kurallar sunucularınızın gönderdiği logları ve güvenlik sensörünün bildirdiklerini okur. Yerleşik kurallar kapatılabilir ama değiştirilemez.';

  @override
  String get securityRulesEmpty => 'Kural yok.';

  @override
  String get securityRuleOn => 'Açık';

  @override
  String get securityRuleOff => 'Kapalı';

  @override
  String get securityRuleBuiltin => 'Yerleşik';

  @override
  String get securityRuleError => 'Değerlendirilmiyor';

  @override
  String securityRuleOpen(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count açık bulgu',
    );
    return '$_temp0';
  }

  @override
  String get securityEvaluation => 'Değerlendirme';

  @override
  String get securityStreamBuiltin => 'Yerleşik kurallar';

  @override
  String get securityStreamCustom => 'Kendi kurallarınız';

  @override
  String securityEvaluatedTo(String when) {
    return 'loglar $when anına kadar okundu';
  }

  @override
  String get securityNotEvaluated => 'henüz değerlendirilmedi';

  @override
  String get securityScansHint =>
      'Her harici tarayıcının son çalışması. Listede olmayan bir kapsam hiç taranmamıştır.';

  @override
  String get securityScansEmpty => 'Henüz hiçbir tarayıcı sonuç göndermedi.';

  @override
  String get securityScanComplete => 'Eksiksiz';

  @override
  String get securityScanPartial => 'Kısmi';

  @override
  String get securityScanFailed => 'Başarısız';

  @override
  String get securityScanReceiving => 'İlk çalışma alınıyor';

  @override
  String get securityScanLastRun => 'Son çalışma';

  @override
  String get securityScanLastComplete => 'Son eksiksiz çalışma';

  @override
  String get securityScanNext => 'Beklenen sonraki çalışma';

  @override
  String get securityNever => 'hiç';

  @override
  String get roleFindingsWriter => 'Bulgu gönderici';

  @override
  String get roleFindingsWriterHint => 'Yalnızca tarayıcı sonucu gönderebilir.';

  @override
  String get ruleTypeSecurityFinding => 'Güvenlik bulgusu';

  @override
  String get ruleTypeSecurityDigest => 'Güvenlik özeti';

  @override
  String get ruleTypeSystem => 'openlog\'un kendisi';

  @override
  String get deliveryKindOpened => 'açılış';

  @override
  String get deliveryKindAcknowledged => 'üstlenildi';

  @override
  String get deliveryKindResolved => 'çözülme';

  @override
  String get deliveryKindRenotify => 'yeniden bildirim';

  @override
  String get deliveryKindTest => 'test';

  @override
  String get deliveryKindFinding => 'güvenlik bulgusu';

  @override
  String get deliveryKindDigest => 'güvenlik özeti';

  @override
  String get securityTabSensors => 'Sensörler';

  @override
  String get securityTabOutbound => 'Giden bağlantılar';

  @override
  String get hostTabSecurity => 'Güvenlik';

  @override
  String securityOnlySubject(String subject) {
    return 'Yalnızca $subject bulguları';
  }

  @override
  String securityRuleReads(String what) {
    return 'Okuduğu veri: $what';
  }

  @override
  String get securityRuleProcesses => 'sensör, süreçler';

  @override
  String get securityRuleConnections => 'sensör, bağlantılar';

  @override
  String get securityRuleFiles => 'sensör, dosyalar';

  @override
  String get securityRuleSignIn => 'openlog girişi';

  @override
  String get securityTabChecks => 'Özel kontroller';

  @override
  String get securityRuleDatabase => 'izlenen veritabanının logu';

  @override
  String get securityRuleChecks => 'özel kontrollerin kendisi';

  @override
  String get securityChecksEmpty => 'Henüz özel kontrol yok.';

  @override
  String get securityCheckOk => 'Temiz';

  @override
  String get securityCheckViolated => 'Bir şey buldu';

  @override
  String get securityCheckError => 'Çalışmıyor';

  @override
  String get securityCheckSilent => 'Sustu';

  @override
  String get securityCheckWaiting => 'Henüz sonuç yok';

  @override
  String get securityCheckNoLog => 'Log gelmiyor';

  @override
  String get securityCheckWatch => 'Veritabanı izlemesi';

  @override
  String get securityCheckOnHost => 'Sunucuda tanımlı';

  @override
  String securityCheckRows(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count satır',
      one: '$count satır',
    );
    return '$_temp0';
  }

  @override
  String securityCheckMoreRows(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count satırdan fazla',
      one: '$count satırdan fazla',
    );
    return '$_temp0';
  }

  @override
  String securityCheckLastRun(String at) {
    return 'Son çalışma: $at';
  }

  @override
  String securityCheckLastLine(String at) {
    return 'Veritabanı logunun son satırı: $at';
  }

  @override
  String get securityCheckHistory => 'Sonuçlar';

  @override
  String get securityCheckNoHistory => 'Henüz çalışmadı.';

  @override
  String securityCheckRuns(int count, String from, String to) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count çalışma',
      one: '$count çalışma',
    );
    return '$_temp0, $from – $to';
  }

  @override
  String get securityCheckOffTitle => 'Bu kontrol kapatılsın mı?';

  @override
  String get securityCheckOffBody =>
      'Bir şey bulacağı zaman kimseye haber verilmez.';

  @override
  String get securityCheckOffConfirm => 'Kapat';

  @override
  String get securityRulePosture => 'sensör, sunucunun ayarları';

  @override
  String get securityRuleHost => 'sunucunun kendisi';

  @override
  String get sensorIntro =>
      'Güvenlik sensörü çalışan sunucular. Sensör, kimin ne yapabileceğini belirleyen dosyaları, başlatılan programları ve açtıkları bağlantıları izler.';

  @override
  String get sensorSearch => 'Sunucu adı veya id';

  @override
  String get sensorEmpty =>
      'Henüz hiçbir sunucuda güvenlik sensörü çalışmıyor.';

  @override
  String get sensorEmptyHint =>
      'Sensör, altyapı agent\'ının yanına kurulan isteğe bağlı bir agent\'tır. Önemli dosyalardaki değişiklikleri, sunucunun başlattığı programları ve giden bağlantılarını bildirir; kurallar da şüpheli olanlardan bulgu açar.';

  @override
  String get sensorDocs => 'Güvenlik sensörünü kur';

  @override
  String get sensorEmptyFiltered => 'Aramaya uyan sensörlü sunucu yok.';

  @override
  String sensorTotal(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count sunucu',
    );
    return '$_temp0';
  }

  @override
  String get sensorStateOk => 'Çalışıyor';

  @override
  String get sensorStateSilent => 'Veri gelmiyor';

  @override
  String get sensorStateDegraded => 'Kısıtlı';

  @override
  String get sensorLastContact => 'Son bağlantı';

  @override
  String get sensorVersion => 'Sürüm';

  @override
  String sensorLearningUdp(String when) {
    return 'Giden UDP $when tarihine kadar öğreniliyor';
  }

  @override
  String sensorUdpGap(String reason) {
    return 'Giden UDP: $reason';
  }

  @override
  String sensorLearning(String when) {
    return 'Giden bağlantıları öğreniyor, bitiş: $when';
  }

  @override
  String sensorLost(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count olay kayboldu',
    );
    return '$_temp0';
  }

  @override
  String sensorQueue(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count olay sunucuda gönderilmeyi bekliyor',
    );
    return '$_temp0';
  }

  @override
  String get sensorRemove => 'Sensörü kaldır';

  @override
  String get sensorRemoveHint =>
      'Bilerek kaldırılan bir sensör içindir. Sunucunun dosyaları ve bağlantıları hakkında bilinenler silinir, bulguları kalır. Yeniden veri gönderen sensör baştan başlar.';

  @override
  String get sensorRemoveConfirm => 'Sensörü kaldır';

  @override
  String get sensorBaseline => 'Şu anki dosyaları yeni referans al';

  @override
  String get sensorBaselineHint =>
      'Yeniden kurulan bir sunucu içindir. Sıradaki eksiksiz rapor, bulgu açılmadan yeni referans olur. Rapor 6 saat içinde veya sensör yeniden başlatıldığında gelir; o zamana kadarki değişiklikler bildirilmez.';

  @override
  String get sensorBaselineConfirm => 'Yeni referansı al';

  @override
  String get sensorBaselineDone => 'Sıradaki eksiksiz rapor referans olacak.';

  @override
  String get sensorTitle => 'Güvenlik sensörü';

  @override
  String sensorNotWatched(String what) {
    return 'İzlenmiyor: $what';
  }

  @override
  String get sensorWatchFiles => 'dosyalar';

  @override
  String get sensorWatchProcesses => 'süreçler';

  @override
  String get sensorWatchConnections => 'bağlantılar';

  @override
  String get sensorFiles => 'İzlenen dosyalar';

  @override
  String get sensorNoFiles =>
      'Sensör henüz dosyaların eksiksiz raporunu göndermedi.';

  @override
  String sensorFileCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count dosya',
    );
    return '$_temp0';
  }

  @override
  String sensorBaselineAt(String when) {
    return 'Referans alındı: $when';
  }

  @override
  String get sensorCategorySshd => 'SSH sunucusu';

  @override
  String get sensorCategoryPam => 'PAM';

  @override
  String get sensorCategorySudoers => 'sudo kuralları';

  @override
  String get sensorCategoryCron => 'Zamanlanmış işler (cron)';

  @override
  String get sensorCategorySystemd => 'systemd birimleri';

  @override
  String get sensorCategoryPreload => 'Kütüphane ön yüklemesi';

  @override
  String get sensorCategoryKeys => 'SSH anahtarları';

  @override
  String get sensorCategorySuid => 'setuid programları';

  @override
  String get sensorChecks => 'Ayar denetimleri';

  @override
  String get sensorChecksHint =>
      'Bu sunucunun ayarları saatte bir, çok okuma gerektirenler 6 saatte bir denetlenir. Yanlış olan şey bulgu olur ve düzeltilince kendiliğinden kapanır. Çalışmayan denetim hiçbir şeyi kapatmaz.';

  @override
  String get sensorChecksNone =>
      'Sensör henüz denetim göndermedi. Denetimler sensörden bir dakika sonra başlar; sensörün eski sürümlerinde yoktur.';

  @override
  String get sensorCheckFine => 'Sorun bulunmadı';

  @override
  String get sensorCheckNotRun => 'Çalışmadı';

  @override
  String get sensorCheckDatabasesName => 'Parolasız veritabanları';

  @override
  String get sensorCheckSshName => 'SSH sunucusu';

  @override
  String get sensorCheckSudoName => 'Parolasız sudo';

  @override
  String get sensorCheckSecretsName => 'Program argümanlarındaki sırlar';

  @override
  String get sensorCheckPackagesName =>
      'Sistem programları ve oturum açma modülleri';

  @override
  String get sensorCheckKernelName => 'Kernel modülleri';

  @override
  String get sensorCheckContainerCodeName => 'Container\'lara eklenen kod';

  @override
  String get sensorCheckWebshellsName => 'Webshell\'ler';

  @override
  String get sensorCheckBackupsName => 'Yedekler';

  @override
  String get sensorCheckServicesName => 'Sürekli yeniden başlayan servisler';

  @override
  String get sensorCheckRebootName => 'Yeniden başlatma bekleyen güncellemeler';

  @override
  String get sensorCheckDecoysName => 'Yem dosyalar';

  @override
  String get hardeningTitle => 'Sertleştirme';

  @override
  String get hardeningHint =>
      'Sunucuyu kırmayı zorlaştıran ayarlar; CIS ölçütlerinden. Çoğu öneridir. Yalnız her dağıtımla açık gelenler, birisi kapattığında bulgu olur.';

  @override
  String hardeningScore(int right, int total) {
    return '$total ayardan $right tanesi doğru';
  }

  @override
  String hardeningMissing(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Bakılacak $count ayar',
    );
    return '$_temp0';
  }

  @override
  String hardeningRight(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Doğru $count ayar',
    );
    return '$_temp0';
  }

  @override
  String get sensorCheckOpenServicesName => 'Parolasız servisler';

  @override
  String get sensorCheckContainersName =>
      'Sunucuda yetkisi olan container\'lar';

  @override
  String get sensorCheckAccountsName => 'Root hesapları ve eksik parolalar';

  @override
  String get sensorCheckPreloadName =>
      'Başka programlara yüklenen kütüphane ve programlar';

  @override
  String get sensorCheckGuardedName => 'Korunan dosyalar';

  @override
  String get sensorCategoryAccounts => 'Hesaplar ve gruplar';

  @override
  String get sensorCategoryProfile => 'Giriş ve açılış betikleri';

  @override
  String get sensorCategoryWatched => 'Sizin yazdığınız dosyalar';

  @override
  String get sensorCategoryPrograms => 'Paketsiz programlar';

  @override
  String get securityRuleInbound => 'sensör, internetten bağlantılar';

  @override
  String get securityRuleProcessAccess => 'sensör, süreçlere erişim';

  @override
  String get evidenceTitle => 'O anda sunucu';

  @override
  String get evidenceHint =>
      'Sensör kritik bir şey gördüğünde, kimse ortalığı toplayamadan yazdı. 30 gün saklanır. Sırlar gizlenmiştir; dosyaların içeriği yoktur.';

  @override
  String get evidenceTruncated =>
      'Küçük kalması için bir kısmı dışarıda bırakıldı.';

  @override
  String get evidenceTriggerSocket => 'Ağ bağlantısına bağlı kabuk';

  @override
  String get evidenceTriggerDeleted => 'Diskte dosyası olmayan program';

  @override
  String get evidenceTriggerGained => 'Süreç root oldu';

  @override
  String get evidenceTriggerWebShell => 'Web sunucusu kabuk başlattı';

  @override
  String get evidenceTriggerShell => 'Kabuk internete bağlandı';

  @override
  String get evidenceTriggerCommand => 'Şüpheli komut';

  @override
  String get evidenceTriggerDecoy => 'Yem dosya açıldı';

  @override
  String get evidenceTriggerGuarded => 'Korunan dosya açıldı';

  @override
  String get evidenceTriggerPreload => 'Kütüphane ön yüklemesi değişti';

  @override
  String get evidenceTriggerPam => 'PAM değişti';

  @override
  String get evidenceProcess => 'Süreç';

  @override
  String get evidenceTree => 'Bütün süreçler';

  @override
  String get evidenceConnections => 'Ağ bağlantıları';

  @override
  String get evidenceLogins => 'Son girişler';

  @override
  String get evidenceFiles => 'Son bir saatte değişen dosyalar';

  @override
  String get evidenceContainers => 'Container\'lar';

  @override
  String get inboundTitle => 'İnternetten gelen bağlantılar';

  @override
  String get inboundHint =>
      'Yalnız bir proxy ya da CDN üzerinden ulaşılması gereken sunucular için. Hangi adreslerin beklendiğini yazın; openlog, bir sunucuya doğrudan bağlanan diğer bütün genel adresleri bildirir. Güvenlik sensörü gerekir.';

  @override
  String get inboundAlerts =>
      'Beklenmeyen adreslerden gelen bağlantıları bildir';

  @override
  String get inboundExpected => 'Beklenen adresler';

  @override
  String get inboundExpectedHint =>
      'Her satıra bir tane: bir adres, bir ağ ya da any; yalnız bir port ve sunucu içinse ardından onlar. Örnekler: CDN\'inizin ağları; any 25; any 443 mail-1.';

  @override
  String get inboundSave => 'Kaydet';

  @override
  String get inboundSaved => 'Kaydedildi.';

  @override
  String get inboundSeen => 'Son 24 saatte bağlananlar';

  @override
  String get inboundNone => 'Hiçbir sensör internetten bağlantı bildirmedi.';

  @override
  String get inboundAllExpected => 'hepsi beklenen';

  @override
  String inboundAddresses(int count, String list) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count beklenmeyen; aralarında $list',
    );
    return '$_temp0';
  }

  @override
  String sensorCheckFindings(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count açık bulgu',
    );
    return '$_temp0';
  }

  @override
  String get sensorChanged => 'Son değişen dosyalar';

  @override
  String get sensorChangedHint =>
      'Referanstan sonraki değişiklikler; en fazla 20 dosya, en yenisi önce.';

  @override
  String get sensorNoChanged =>
      'Referanstan beri izlenen hiçbir dosya değişmedi.';

  @override
  String get sensorPristine => 'paketteki haliyle';

  @override
  String get sensorNotPristine => 'paketteki halinden farklı';

  @override
  String get sensorNoPackage => 'Paketi yok';

  @override
  String get sensorEvents => 'Programlar ve bağlantılar';

  @override
  String get sensorEventsHint =>
      'Seçili zaman aralığında sunucunun başlattığı programlar ve açtığı bağlantılar, en yenisi önce. 30 gün saklanır.';

  @override
  String get sensorEventSearch => 'Komut, program, kullanıcı veya adres';

  @override
  String get sensorKindProcess => 'Program';

  @override
  String get sensorKindConnection => 'Bağlantı';

  @override
  String sensorStartedBy(String parent) {
    return 'başlatan: $parent';
  }

  @override
  String sensorLoginUser(String user) {
    return 'oturum açan: $user';
  }

  @override
  String get sensorInContainer => 'container içinde';

  @override
  String sensorTimes(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count kez',
    );
    return '$_temp0';
  }

  @override
  String get sensorNoEvents => 'Bu zaman aralığında eşleşen bir şey yok.';

  @override
  String sensorShowMore(int count) {
    return 'En fazla $count satır göster';
  }

  @override
  String sensorMoreExist(int count) {
    return 'Yalnızca en yeni $count satır gösteriliyor. Diğerleri için daha kısa bir zaman aralığı seçin veya arama yapın.';
  }

  @override
  String get dmarcIntro =>
      'Alan adlarınız adına kimler e-posta gönderiyor? Alıcılar (e-posta servisleri) bunu her gün, alan adının DMARC kaydındaki rua= adresine bildirir; openlog bu raporları okur.';

  @override
  String get dmarcDomains => 'Alan adları';

  @override
  String get dmarcDomainsHint =>
      'Size ait olduğu doğrulanmış alan adları, son 30 gün. Başka alan adlarıyla ilgili raporlar kullanılmaz.';

  @override
  String get dmarcNoDomains =>
      'Henüz doğrulanmış alan adı yok; bu yüzden hiçbir rapor kullanılmıyor.';

  @override
  String get dmarcPolicy => 'Politika';

  @override
  String get dmarcMessages => 'E-posta';

  @override
  String get dmarcPassed => 'DMARC\'tan geçen';

  @override
  String get dmarcSources => 'Göndericiler';

  @override
  String get dmarcSourcesHint =>
      'From alanında bu alan adıyla e-posta gönderen adresler; karar bekleyenler önce. SPF ve DKIM, bu alan adı için geçtiyse sayılır. Rapor, onu gönderenin beyanıdır.';

  @override
  String get dmarcLastReport => 'Son rapor';

  @override
  String get dmarcNoReports => '30 gündür rapor yok';

  @override
  String get dmarcNotCurrent =>
      '3 gündür rapor yok, bulgular olduğu gibi kalıyor';

  @override
  String get dmarcReady => 'p=reject için hazır';

  @override
  String get dmarcLastSeen => 'Son görülme';

  @override
  String get dmarcAllow => 'İzin ver';

  @override
  String get dmarcAllowed => 'İzinli';

  @override
  String get dmarcAllowedHint =>
      'Haklı nedenle geçemeyen yönlendiriciler ve e-posta listeleri. Bilinmeyen gönderici olarak bildirilmezler; geçemedikleri sürece de daha sıkı politika önerilmez.';

  @override
  String get dmarcNoAllowed => 'Yok.';

  @override
  String get dmarcNetwork => 'Adres ya da ağ';

  @override
  String get dmarcNetworkHint => 'En geniş /16, IPv6 için /32.';

  @override
  String get dmarcMailbox => 'Raporların geldiği posta kutusu';

  @override
  String get dmarcMailboxHint =>
      'Saatte bir, 993 portundan TLS\'li IMAP ile okunur. openlog klasörü salt okunur açar: hiçbir e-posta işaretlenmez, taşınmaz, silinmez. Başka e-posta gelmeyen bir kutu kullanın.';

  @override
  String get dmarcNoSecretsKey =>
      'Sunucuda OPENLOG_SECRETS_KEY tanımlı olmadığı için parola saklanamaz. Raporlar yine de dosya olarak yüklenebilir.';

  @override
  String get dmarcLastRead => 'Son deneme';

  @override
  String get dmarcReadNow => 'Şimdi oku';

  @override
  String get dmarcReadAgain => 'Baştan oku';

  @override
  String get dmarcReadAgainConfirm => 'Bütün e-postaları yeniden oku';

  @override
  String get dmarcReadRequested => 'Bir dakika içinde okunur.';

  @override
  String get dmarcAddress => 'Adres';

  @override
  String get dmarcConfirmDelete => 'İzni sil';

  @override
  String dmarcUnproven(String domains) {
    return 'Doğrulanmadığı için kullanılmayan alan adları: $domains.';
  }

  @override
  String dmarcPercent(String percent) {
    return 'e-postaların $percent kadarına';
  }

  @override
  String get dmarcStateOk => 'Okundu';

  @override
  String get dmarcStateFailed => 'Okunamıyor';

  @override
  String get dmarcStateWaiting => 'Henüz okunmadı';

  @override
  String get dmarcSourceUnauthorized => 'Bilinmeyen gönderici';

  @override
  String get dmarcSourceAllowed => 'İzinli';

  @override
  String get dmarcSourcePasses => 'Geçiyor';

  @override
  String get dmarcSourcePartly => 'Kısmen geçiyor';

  @override
  String get dmarcSourceFails => 'Geçmiyor';

  @override
  String get dmarcFormHost => 'E-posta sunucusu';

  @override
  String get dmarcFormHostHint =>
      'Port olmadan yalnızca adı. Boşsa posta kutusu okunmaz.';

  @override
  String get dmarcFormUsername => 'Kullanıcı adı';

  @override
  String get dmarcFormPassword => 'Parola';

  @override
  String get dmarcFormPasswordHint =>
      'Birçok e-posta servisi uygulama parolası ister. Şifreli saklanır ve bir daha gösterilmez.';

  @override
  String get dmarcFormPasswordKept => 'Boş bırakırsanız kayıtlı olan kalır.';

  @override
  String get dmarcFormFolder => 'Klasör';

  @override
  String get dmarcFormMin => 'Kaç e-postadan sonra bildirilsin';

  @override
  String get dmarcFormMinHint =>
      '7 günde bundan fazlasını gönderen ve hiçbiri geçmemiş göndericiler bildirilir.';

  @override
  String get dmarcFormRemove => 'Posta kutusunu kaldır';

  @override
  String get dmarcFormRemoveConfirm => 'Kutuyu ve parolayı kaldır';

  @override
  String get originIntro =>
      'Sunucularınızda çalışanlar CI\'ınızdan mı geliyor? CI ne ürettiğini, güvenlik sensörü ve altyapı agent\'ı neyin çalıştığını söyler; openlog ikisini karşılaştırır.';

  @override
  String get originHosts => 'Sunucu';

  @override
  String get originBuildCount => 'Build';

  @override
  String get originLastBuild => 'Son build';

  @override
  String get originNoBuilds =>
      'CI henüz build göndermedi. Aşağıdaki adımı pipeline\'ınıza ekleyin.';

  @override
  String get originBuildsSilent =>
      'CI 30 gündür hiçbir şey göndermedi. Gönderene kadar açık bulgular açık kalır.';

  @override
  String get originPrograms => 'Çalışanlar';

  @override
  String get originProgramsHint =>
      'Servislerin çalıştırdığı programlar (dağıtım paketlerinden gelenler hariç) ve ayarlarda adı geçen container image\'ları.';

  @override
  String get originUsedBy => 'Çalıştıran';

  @override
  String get originFrom => 'Geldiği yer';

  @override
  String get originSince => 'Ne zamandır';

  @override
  String get originSearchPlaceholder => 'Yol, image, servis';

  @override
  String get originNotCompared => 'Karşılaştırılmadı';

  @override
  String originBefore(String build) {
    return 'Önceki: $build';
  }

  @override
  String originAcceptedBy(String who, String reason) {
    return '$who kabul etti: $reason';
  }

  @override
  String get originNoHosts =>
      'Henüz hiçbir sunucu ne çalıştırdığını bildirmedi. Programlar için güvenlik sensörü, image\'lar için ayarlarda image adı gerekir.';

  @override
  String get originNoPrograms => 'Eşleşen yok.';

  @override
  String get originScope =>
      'Python, Node.js, Java gibi bir yorumlayıcıyla çalışan servisler kontrol edilmez, çünkü kodları tek dosya değildir. Kontrol edilmeleri için image olarak yayınlayın.';

  @override
  String get originHostTitle => 'Programlar ve geldikleri yer';

  @override
  String get originHostNone => 'Bu sunucunun programları henüz bilinmiyor.';

  @override
  String get originBuilds => 'Build\'ler';

  @override
  String get originBuildsHint =>
      'Gelen son 10 build. 400 gün, ayrıca onlardan çıkan bir şey çalıştığı sürece saklanırlar.';

  @override
  String get originVerdict => 'Sonuç';

  @override
  String get originStateOff => 'Kapalı';

  @override
  String get originHintOff => 'Hiçbir şey karşılaştırılmaz.';

  @override
  String get originStatePreview => 'Önizleme';

  @override
  String get originHintPreview =>
      'Her şey karşılaştırılıp burada gösterilir, hiçbir şey bildirilmez.';

  @override
  String get originStateOn => 'Açık';

  @override
  String get originHintOn => 'Hiçbir build\'den çıkmamış olanlar bulgu olur.';

  @override
  String get originVerdictChanged => 'Build olmadan değişti';

  @override
  String get originVerdictUnknown => 'Hiçbir build\'de yok';

  @override
  String get originVerdictWaiting => 'Yeni, build\'i bekleniyor';

  @override
  String get originVerdictUnchecked => 'Kontrol edilemiyor';

  @override
  String get originVerdictMatch => 'Build\'den geliyor';

  @override
  String get originVerdictOutside => 'Kapsam dışı';

  @override
  String get originSkippedInterpreter =>
      'Yorumlayıcıyla çalışıyor: kodu tek dosya değil';

  @override
  String get originSkippedTooLarge => '512 MB\'tan büyük';

  @override
  String get originSkippedUnreadable => 'Sensör okuyamadı';

  @override
  String get originSkippedNoDigest =>
      'Bu sunucunun agent\'ı digest bildirmiyor; güncelleyin';

  @override
  String get originAcceptReason => 'Şu an çalışanları kabul et';

  @override
  String get originAcceptHint =>
      'Başlangıç için: her şey CI bildirmeye başlamadan önce üretilmişken. Her program olduğu hâliyle kabul edilir; sonraki sürümü diğerleri gibi kontrol edilir.';

  @override
  String get originAcceptPlaceholder =>
      'Gerekçe, örneğin: CI bildirmeye başlamadan önce üretildi';

  @override
  String get originAcceptConfirm => 'Kalıcı olarak kabul et';

  @override
  String get originFormTitle => 'CI\'dan gelmesi gerekenler';

  @override
  String get originFormPaths => 'Programlar';

  @override
  String get originFormPathsHint =>
      'Her satıra bir yol. * tek bir adın, sondaki /** altındaki her şeyin yerine geçer.';

  @override
  String get originFormImages => 'Image\'lar';

  @override
  String get originFormImagesHint =>
      'Her satıra bir tane: kendi image\'larınızın adı nasıl başlıyor.';

  @override
  String get originFormState => 'Bulgular';

  @override
  String get originFormConfirm => 'Aç ve bulguları oluştur';

  @override
  String get originFormSaved => 'Kaydedildi. Sonuç bir dakika içinde gelir.';

  @override
  String dmarcUnauthorizedCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count bilinmeyen gönderici',
      one: '$count bilinmeyen gönderici',
    );
    return '$_temp0';
  }

  @override
  String dmarcResultAdded(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count yeni rapor',
      one: '$count yeni rapor',
    );
    return '$_temp0';
  }

  @override
  String originWouldReport(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count program ya da image bulgu olurdu',
      one: '$count program ya da image bulgu olurdu',
    );
    return '$_temp0';
  }

  @override
  String originSilentHosts(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other:
          '$count sunucu 3 saattir ne çalıştırdığını bildirmedi. Oradaki açık bulgular açık kalır.',
      one:
          '$count sunucu 3 saattir ne çalıştırdığını bildirmedi. Oradaki açık bulgular açık kalır.',
    );
    return '$_temp0';
  }

  @override
  String originAcceptAction(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count tanesini kabul et',
      one: '$count tanesini kabul et',
    );
    return '$_temp0';
  }

  @override
  String originAcceptDone(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count tanesi kabul edildi.',
      one: '$count tanesi kabul edildi.',
    );
    return '$_temp0';
  }

  @override
  String originOpens(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other:
          'Bu, şimdi $count bulgu açar. Elle deploy edilen programları orada gerekçe ve tarihle kabul edin.',
      one:
          'Bu, şimdi $count bulgu açar. Elle deploy edilen programı orada gerekçe ve tarihle kabul edin.',
    );
    return '$_temp0';
  }

  @override
  String originArtifacts(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count çıktı',
      one: '$count çıktı',
    );
    return '$_temp0';
  }

  @override
  String dmarcResultDuplicate(int count) {
    return '$count zaten biliniyor';
  }

  @override
  String dmarcResultOld(int count) {
    return '$count 30 günden eski';
  }

  @override
  String dmarcResultNoReport(int count) {
    return '$count rapor içermiyor';
  }

  @override
  String dmarcResultFull(int count) {
    return '$count depo dolduğu için alınmadı';
  }

  @override
  String dmarcResultUnproven(int count) {
    return '$count başka alan adlarıyla ilgili';
  }

  @override
  String get securityTabOrigin => 'Program kaynağı';

  @override
  String get securityTabDmarc => 'E-posta göndericileri';

  @override
  String get roleBuildWriter => 'Build gönderici';

  @override
  String get roleBuildWriterHint =>
      'Yalnızca CI\'ın ne ürettiğini bildirir. Hiçbir şey okuyamaz.';

  @override
  String get dmarcProveHint =>
      'Alan adını web\'de, tarayıcı sayfasında ekleyip doğrulayın.';

  @override
  String dmarcSummary(int reports, int reporters) {
    return '$reporters alıcıdan $reports rapor';
  }

  @override
  String get dmarcUploadHint =>
      'XML, gzip, zip ya da kaydedilmiş e-posta; en fazla 16 MB.';

  @override
  String get originStepHint =>
      'GitHub Actions, GitLab CI ve Jenkins adımları rehberde.';

  @override
  String get originGuide => 'Rehberi aç';

  @override
  String get dmarcSettings => 'Posta kutusu ayarları';

  @override
  String get originSettingsOpen => 'Ayarlar';

  @override
  String get outboundIntro =>
      'Hangi programın nereye bağlanabileceği. Her sunucu önce 7 gün izlenir; programlarının bağlandığı yerler sonra burada listelenir ve izinli kalıp kalmayacağına siz karar verirsiniz.';

  @override
  String get outboundAlerts => 'İzin listesi dışındaki bağlantılarda alarm ver';

  @override
  String get outboundAlertsHint =>
      'Açıkken, hiçbir kuralın izin vermediği bağlantı bulguya dönüşür. Hâlâ öğrenen sunucular hariç tutulur.';

  @override
  String get outboundLearning => 'Hâlâ öğrenen sunucu';

  @override
  String get outboundLearningUdp => 'UDP\'yi hâlâ öğrenen sunucu';

  @override
  String get outboundLearned => 'Öğrenmesi biten sunucu (7 gün)';

  @override
  String get outboundProposed => 'Önerilenler';

  @override
  String get outboundProposedHint =>
      'Sunucular öğrenirken görülen ve hiçbir kuralın kapsamadığı bağlantılar.';

  @override
  String get outboundNoProposals => 'Karar bekleyen bağlantı yok.';

  @override
  String outboundSelectAll(int count) {
    return 'Tümünü seç ($count)';
  }

  @override
  String get outboundAllowSelected => 'Seçilenlere izin ver';

  @override
  String get outboundRejectSelected => 'Seçilenleri reddet';

  @override
  String get outboundSingle => 'Tek tek karar verin';

  @override
  String get outboundSingleHint =>
      'Bu programların öğrenme sırasında yaptıkları neyin normal olduğunu pek göstermez; bu yüzden diğerleriyle birlikte seçilmezler.';

  @override
  String get outboundToolReason => 'nereye denirse oraya bağlanır';

  @override
  String get outboundToolShell => 'Shell';

  @override
  String get outboundToolInterpreter => 'Yorumlayıcı';

  @override
  String get outboundToolDownload => 'İndirme aracı';

  @override
  String get outboundAllow => 'İzin ver';

  @override
  String get outboundReject => 'Reddet';

  @override
  String get outboundAllowed => 'İzin verildi';

  @override
  String get outboundRejected => 'Reddedildi';

  @override
  String get outboundRules => 'Kurallar';

  @override
  String get outboundRulesHint =>
      'Reddedilen bağlantı yeniden önerilmez ama izin listesinin dışında kalır.';

  @override
  String get outboundNoRules => 'Henüz bir karar verilmedi.';

  @override
  String get outboundDelete => 'Sil';

  @override
  String get outboundDeleteTitle => 'Bu kural silinsin mi?';

  @override
  String get outboundDeleteBody => 'Kapsadığı bağlantılar yeniden önerilir.';

  @override
  String get outboundDeleteConfirm => 'Kuralı sil';

  @override
  String get outboundAllHosts => 'Tüm sunucular';

  @override
  String outboundSeenOn(int count) {
    return '$count sunucuda görüldü';
  }

  @override
  String get outboundAnyPort => 'Tüm portlar';

  @override
  String get outboundInternal => 'Kendi ağınız';

  @override
  String get outboundAnywhere => 'Tüm adresler';

  @override
  String get outboundProgram => 'Program';

  @override
  String get outboundDestination => 'Hedef';

  @override
  String get outboundPort => 'Port';

  @override
  String get outboundProtocol => 'Protokol';

  @override
  String get outboundBothProtocols => 'TCP ve UDP';

  @override
  String get outboundOnlyUdp => 'Yalnız UDP';

  @override
  String get outboundHost => 'Sunucu';

  @override
  String get outboundDecision => 'Karar';

  @override
  String get outboundShowMore => 'Daha fazla göster';

  @override
  String get outboundFormTitle => 'Kural ekle';

  @override
  String get outboundProgramHint => 'Programın tam yolu.';

  @override
  String get outboundDestinationHint =>
      'Bir adres, bir ağ, internal (kendi ağınız) veya any (tüm adresler).';

  @override
  String get outboundPortHint => '0, tüm portlar demektir.';

  @override
  String get outboundHostHint =>
      'Sensörlü bir sunucunun adı veya id\'si. Boşsa tüm sunucular.';

  @override
  String get outboundUnknownHost =>
      'Bu ada veya id\'ye sahip sensörlü bir sunucu yok ya da aynı adı birden fazla sunucu kullanıyor.';

  @override
  String get outboundAdd => 'Kuralı ekle';

  @override
  String get securityTabLearning => 'Öğrenme';

  @override
  String get learningIntro =>
      'Bazı kurallar yeni olanı bildirir. Önce bir host\'ta neyin normal olduğunu öğrenir ve bu sırada sessiz kalır.';

  @override
  String learningNotice(int count, String until, String rules) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other:
          '$count kural hâlâ neyin normal olduğunu öğreniyor ve yeni olanı henüz bildirmiyor; bitiş: $until: $rules.',
    );
    return '$_temp0';
  }

  @override
  String learningImmediate(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count kural baştan beri bildiriyor',
    );
    return '$_temp0';
  }

  @override
  String get coverageTitle => 'Ne izleniyor';

  @override
  String get coverageHint =>
      'Bulgu olmaması iki anlama gelebilir: ya bir şey olmadı ya da bakan yok. Bu sayfa ikisini ayırır.';

  @override
  String get coverageNoChannel => 'Bir şey bulunursa kimsenin haberi olmuyor';

  @override
  String get coverageNoChannelHint =>
      'Hiçbir kanal güvenlik mesajı almıyor; bir saldırı yalnız burada görünür. E-posta, Slack ya da Telegram gibi bir kanal ekleyin ya da var olan birini seçin.';

  @override
  String get coverageAddChannel => 'Kanal ekle';

  @override
  String get coverageChooseChannel => 'Kanal seç';

  @override
  String coverageGroupsTodo(int count) {
    return 'Sizden bir şey bekliyor ($count)';
  }

  @override
  String coverageGroupsOptional(int count) {
    return 'Ekleyebileceğiniz ek koruma ($count)';
  }

  @override
  String coverageGroupsOn(int count) {
    return 'İzleniyor ($count)';
  }

  @override
  String get coverageStatesOn => 'Açık';

  @override
  String get coverageStatesWaiting => 'Bekliyor';

  @override
  String get coverageStatesOff => 'Kapalı';

  @override
  String coverageOfHosts(int on, int total) {
    return '$total host\'un $on tanesi';
  }

  @override
  String get coverageSetUp => 'Ayarla';

  @override
  String get coverageEvaluatedAt => 'Şu anki durum:';

  @override
  String get coverageAreasChannelsName => 'Mesajlar';

  @override
  String get coverageAreasChannelsAbout =>
      'Bulguların hemen gönderildiği yer: e-posta, Slack, Telegram ve diğerleri.';

  @override
  String get coverageAreasSensorsName => 'Güvenlik sensörü';

  @override
  String get coverageAreasSensorsAbout =>
      'Host\'ta değişen dosyaları, başlayan programları ve bağlantıları gören küçük bir program.';

  @override
  String get coverageAreasSystemLogName => 'Sistem logu';

  @override
  String get coverageAreasSystemLogAbout =>
      'Girişler, sudo ve hesaplar. Bu olmadan kimin giriş yaptığını kimse görmez.';

  @override
  String get coverageAreasProcessesName => 'Başlayan programlar';

  @override
  String get coverageAreasProcessesAbout =>
      'Başlamaması gereken programlar; örneğin web sunucusunun açtığı bir shell.';

  @override
  String get coverageAreasConnectionsName => 'Giden bağlantılar';

  @override
  String get coverageAreasConnectionsAbout =>
      'Bir programın daha önce hiç konuşmadığı adreslere bağlantılar.';

  @override
  String get coverageAreasPortsName => 'Yeni dinleyen portlar';

  @override
  String get coverageAreasPortsAbout =>
      'Başka makinelerin birden erişebildiği bir program.';

  @override
  String get coverageAreasSetupName => 'Host ayarları';

  @override
  String get coverageAreasSetupAbout =>
      'Zayıf ayarlar; örneğin parola kabul eden SSH.';

  @override
  String get coverageAreasBackupsName => 'Yedekler';

  @override
  String get coverageAreasBackupsAbout =>
      'Yedeklerin hâlâ alınıp alınmadığı ve okunabildiği.';

  @override
  String get coverageAreasDecoyFilesName => 'Yem dosyalar';

  @override
  String get coverageAreasDecoyFilesAbout =>
      'Kimsenin ihtiyacı olmayan dosyalar. Birini açan, bir şey arıyordur.';

  @override
  String get coverageAreasDecoySshName => 'Yem SSH hesapları';

  @override
  String get coverageAreasDecoySshAbout =>
      'Hiçbir yerde olmayan hesap adları. Birini deneyen, adı ancak bir saldırganın bakacağı yerde bulmuştur.';

  @override
  String get coverageAreasVulnerabilitiesName => 'Açığı olan paketler';

  @override
  String get coverageAreasVulnerabilitiesAbout =>
      'Bilinen güvenlik açığı olan kurulu yazılımlar.';

  @override
  String get coverageAreasDatabasesName => 'Veritabanları';

  @override
  String get coverageAreasDatabasesAbout =>
      'Veritabanında olmaması gereken değişiklikler; örneğin yeni bir yönetici.';

  @override
  String get coverageAreasCustomChecksName => 'Kendi kontrolleriniz';

  @override
  String get coverageAreasCustomChecksAbout =>
      'Veritabanlarınıza yalnız sizin yazabileceğiniz sorular.';

  @override
  String get coverageAreasScanNetworkName => 'Ağ taraması';

  @override
  String get coverageAreasScanNetworkAbout =>
      'Sunucularınıza bir saldırgan gibi dışarıdan bakar.';

  @override
  String get coverageAreasScanWebName => 'Web sitesi taraması';

  @override
  String get coverageAreasScanWebAbout =>
      'Web sitelerinizde bilinen açıkları arar.';

  @override
  String get coverageAreasScanGithubName => 'GitHub';

  @override
  String get coverageAreasScanGithubAbout =>
      'Repolarınızdaki gizli bilgiler, ayarlar ve yetkiler.';

  @override
  String get coverageAreasScanImageName => 'Container image\'ları';

  @override
  String get coverageAreasScanImageAbout =>
      'Çalıştırdığınız image\'lardaki bilinen açıklar.';

  @override
  String get coverageAreasCodeScansName => 'Kod taramaları';

  @override
  String get coverageAreasCodeScansAbout =>
      'CI\'ınızda çalışan tarayıcıların sonuçları.';

  @override
  String get coverageAreasOutsideName => 'İnternetten ulaşılan portlar';

  @override
  String get coverageAreasOutsideAbout =>
      'Herkese açık bir port dizininin adresleriniz için söyledikleri. Adresleriniz o dizine gider, bu yüzden siz açana kadar kapalıdır.';

  @override
  String get coverageAreasInboundName => 'Sunuculara internetten kim ulaşıyor';

  @override
  String get coverageAreasInboundAbout =>
      'Proxy ya da CDN arkasındaki sunucular: başka bir genel adres doğrudan bağlanınca söyler. Kimin beklendiğini siz yazarsınız.';

  @override
  String get coverageAreasDmarcName => 'E-posta göndericileri';

  @override
  String get coverageAreasDmarcAbout =>
      'Alan adlarınız adına kimin e-posta gönderdiği.';

  @override
  String get coverageAreasProgramOriginName => 'Program kaynağı';

  @override
  String get coverageAreasProgramOriginAbout =>
      'Çalışanın sizin CI\'ınızda üretilip üretilmediği.';

  @override
  String get coverageAreasMachinesName => 'Bilinmeyen makineler';

  @override
  String get coverageAreasMachinesAbout => 'Ağınızdaki yeni makineler.';

  @override
  String get coverageAreasReviewName => 'AI ile inceleme';

  @override
  String get coverageAreasReviewAbout =>
      'Claude bir bulguya bakar ve ne düşündüğünü söyler.';

  @override
  String get coverageAreasBlockingName => 'Adres engelleme';

  @override
  String get coverageAreasBlockingAbout =>
      'Bulgudan çıkmadan bir adresi firewall\'unuzda engellemek.';

  @override
  String get coverageAreasHostIdentityName => 'Host kimliği';

  @override
  String get coverageAreasHostIdentityAbout =>
      'Başka birinin bir host adına veri göndermesini önler.';

  @override
  String get coverageReasonsNoChannel =>
      'Hiçbir kanal güvenlik mesajı almıyor.';

  @override
  String get coverageReasonsNoHosts => 'Henüz veri gönderen Linux host yok.';

  @override
  String get coverageReasonsSomeHosts =>
      'Her host\'ta yok. Hangilerinde eksik olduğu aşağıdaki listede.';

  @override
  String get coverageReasonsNotInstalled =>
      'Güvenlik sensörü hiçbir host\'ta kurulu değil.';

  @override
  String get coverageReasonsNotSet => 'Henüz ayarlanmadı.';

  @override
  String get coverageReasonsSwitchedOff => 'Bir kişi kapattı.';

  @override
  String get coverageReasonsNoData => 'Henüz veri gelmedi.';

  @override
  String get coverageReasonsNoScanner => 'Taramalar kapalı ya da tarayıcı yok.';

  @override
  String get coverageReasonsNoTarget =>
      'Tarayıcının bakacağı bir yer yok. Bir hedef ekleyin.';

  @override
  String get coverageReasonsObserve =>
      'Yalnız izliyor, hiçbir şeyi reddetmiyor.';

  @override
  String get coverageHosts => 'Host\'lar';

  @override
  String get coverageHostsHint =>
      'Her Linux host\'tan ne görüldüğü. En çok eksiği olan başta.';

  @override
  String coverageAllHosts(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count host\'un tümünü göster',
      one: '$count host\'u göster',
    );
    return '$_temp0';
  }

  @override
  String get coveragePartsSensor => 'Sensör';

  @override
  String get coveragePartsSystemLog => 'Sistem logu';

  @override
  String get coveragePartsFiles => 'Dosyalar';

  @override
  String get coveragePartsProcesses => 'Programlar';

  @override
  String get coveragePartsConnections => 'Bağlantılar';

  @override
  String get coveragePartsDecoyFiles => 'Yem dosyalar';

  @override
  String get coverageSensorStatesOk => 'Çalışıyor';

  @override
  String get coverageSensorStatesSilent => 'Sessiz';

  @override
  String get coverageSensorStatesDegraded => 'Yalnız bir kısmını görüyor';

  @override
  String get coverageSensorStatesNone => 'Kurulu değil';

  @override
  String get coverageYes => 'Var';

  @override
  String get coverageNo => 'Yok';

  @override
  String get coverageAttack => 'Saldırı yolları (MITRE ATT&CK)';

  @override
  String get coverageAttackHint =>
      'ATT&CK, saldırganların neler yaptığının herkese açık listesidir. openlog bunların hepsini göremez; kurallarının neye baktığı burada.';

  @override
  String coverageAttackCount(int on, int total) {
    return 'openlog\'un kuralı olan $total tekniğin $on tanesi şu an izleniyor.';
  }

  @override
  String coverageTechniques(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count teknik',
      one: '$count teknik',
    );
    return '$_temp0';
  }

  @override
  String coverageQuietRules(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count kural ne olursa olsun şu an bir şey bulamaz',
      one: '$count kural ne olursa olsun şu an bir şey bulamaz',
    );
    return '$_temp0';
  }

  @override
  String get coverageRuleReasonsDisabled => 'Kapatılmış.';

  @override
  String get coverageRuleReasonsNoData => 'Okuduğu veri gelmiyor.';

  @override
  String get coverageRuleReasonsFailing => 'Değerlendirilemiyor.';

  @override
  String get coverageRuleReasonsOutdated => 'Son sonucu çok eski.';

  @override
  String get systemLogTitle => 'Sistem logunu aç';

  @override
  String systemLogMissing(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other:
          '$count host sistem logu göndermiyor. Oradaki girişleri, sudo\'yu ve yeni hesapları kimse görmüyor.',
      one:
          '$count host sistem logu göndermiyor. Oradaki girişleri, sudo\'yu ve yeni hesapları kimse görmüyor.',
    );
    return '$_temp0';
  }

  @override
  String get systemLogHow =>
      'Bunu host\'ta çalıştırın. openlog agent\'ı sistem logunu okumaya başlar:';

  @override
  String get systemLogAfter =>
      'İlk satırların gelmesi bir dakika sürer. Host\'ta güncel bir openlog agent\'ı gerekir.';

  @override
  String get protectionTitle => 'Korumayı zayıflatan değişiklikler';

  @override
  String get protectionHint =>
      'Bir hesabı ele geçiren önce alarmı kapatır. Bu yüzden böyle her değişiklik, kim yaparsa yapsın, burada listelenir ve kanallarınıza bildirilir. Yapan siz değilseniz geri alın ve o hesaba bakın.';

  @override
  String get protectionEmpty => 'Kimse korumayı zayıflatmadı.';

  @override
  String get protectionEveryRule => 'tüm kurallar';

  @override
  String protectionTold(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count kanala bildirildi.',
      one: '$count kanala bildirildi.',
    );
    return '$_temp0';
  }

  @override
  String get protectionToldNobody => 'Kimseye bildirilmedi.';

  @override
  String get protectionUndo => 'Geri al';

  @override
  String get protectionConfirmUndo => 'Evet, eski hâline getir';

  @override
  String get protectionUndone => 'Geri alındı';

  @override
  String get protectionByHand => 'Buradan geri alınamaz';

  @override
  String get protectionIdentityModesOff => 'kapalı';

  @override
  String get protectionIdentityModesObserve => 'yalnız izleme';

  @override
  String get protectionIdentityModesEnforce => 'zorunlu';

  @override
  String get protectionKindsRuleOff => 'Kural kapatıldı';

  @override
  String get protectionKindsRuleDeleted => 'Kural silindi';

  @override
  String get protectionKindsRuleLowered =>
      'Bir kuralın önem derecesi düşürüldü';

  @override
  String get protectionKindsChannelRemoved =>
      'Kanal artık güvenlik mesajı almıyor';

  @override
  String get protectionKindsChannelChanged =>
      'Kanal artık başka bir yere gönderiyor';

  @override
  String get protectionKindsThresholdRaised =>
      'Daha az bulgu hemen gönderiliyor; yalnız bu önem derecesinden itibaren';

  @override
  String get protectionKindsDigestOff => 'Günlük özet kapatıldı';

  @override
  String get protectionKindsDecoysRemoved => 'Yem SSH hesapları kaldırıldı';

  @override
  String get protectionKindsLogKeepShortened =>
      'Giriş logları daha az gün saklanıyor';

  @override
  String get protectionKindsMute => 'Tüm mesajlar susturuldu';

  @override
  String get protectionKindsLearningEnded => 'Öğrenme erken bitirildi';

  @override
  String get protectionKindsStrictOff => 'Katı kip kapatıldı';

  @override
  String get protectionKindsExceptionWide => 'Birçok bulgu için tek istisna';

  @override
  String get protectionKindsOutboundOff =>
      'Yeni giden bağlantılar artık bildirilmiyor';

  @override
  String get protectionKindsInboundOff =>
      'İnternetten gelen bağlantılar artık bildirilmiyor';

  @override
  String get protectionKindsSensorRemoved => 'Güvenlik sensörü kaldırıldı';

  @override
  String get protectionKindsBaselineReset =>
      'Bir host\'un bütün dosyaları bundan sonra normal sayılıyor';

  @override
  String get protectionKindsScannerOff => 'Taramalar kapatıldı';

  @override
  String get protectionKindsScannerRemoved => 'Tarayıcı kaldırıldı';

  @override
  String get protectionKindsScanTargetOff => 'Artık taranmıyor';

  @override
  String get protectionKindsFirewallOff =>
      'Engelleme için kullanılan firewall kapatıldı ya da kaldırıldı';

  @override
  String get protectionKindsReviewOff => 'AI ile inceleme kapatıldı';

  @override
  String get protectionKindsOriginOff => 'Program kaynağına artık bakılmıyor';

  @override
  String get protectionKindsCheckOff => 'Özel kontrol kapatıldı';

  @override
  String get protectionKindsCheckDeleted => 'Özel kontrol silindi';

  @override
  String get protectionKindsIdentityMode => 'Host kimliği gevşetildi';

  @override
  String get protectionKindsTwoFactorOff =>
      'İki adımlı giriş artık zorunlu değil';

  @override
  String get protectionKindsBackupOff =>
      'openlog\'un kendi yedekleri kapatıldı';

  @override
  String get protectionKindsBackupTestOff =>
      'openlog yedeklerinin geri yükleme denemesi kapatıldı';

  @override
  String get protectionKindsBackupKeyChanged =>
      'openlog yedeklerinin şifreleme anahtarı değişti ya da kaldırıldı';

  @override
  String get securityLogIntro =>
      'Girişler, sudo ve hesaplarla ilgili log satırları. Diğer loglardan uzun saklanır, çünkü bir saldırı çoğu zaman haftalar sonra fark edilir.';

  @override
  String securityLogKeep(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count gün saklanır; Ayarlar\'dan değiştirilir.',
      one: '$count gün saklanır; Ayarlar\'dan değiştirilir.',
    );
    return '$_temp0';
  }

  @override
  String get securityLogSearch => 'Ara';

  @override
  String get securityLogSearchPlaceholder => 'Kullanıcı, adres ya da program';

  @override
  String get securityLogRange => 'Zaman';

  @override
  String securityLogLastDays(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Son $count gün',
      one: 'Son 24 saat',
    );
    return '$_temp0';
  }

  @override
  String get securityLogSubmit => 'Ara';

  @override
  String get securityLogEmpty =>
      'Uyan satır yok. Sistem logu göndermeyen host burada görünmez; hangileri olduğu Kapsam sayfasında.';

  @override
  String get securityLogNewer => 'Daha yeni';

  @override
  String get securityLogOlder => 'Daha eski';

  @override
  String get allowPort =>
      'Bu programın bu portu dinleyebileceğini söylüyorsunuz. Bir daha bildirilmez ve bununla ilgili açık bulgular kapanır.';

  @override
  String get allowOutbound =>
      'Bu programın oraya bağlanabileceğini söylüyorsunuz. Bir daha bildirilmez ve bununla ilgili açık bulgular kapanır.';

  @override
  String get allowWhere => 'Nerede geçerli?';

  @override
  String allowThisHost(String host) {
    return 'Yalnız $host';
  }

  @override
  String get allowEveryHost => 'Tüm host\'larda';

  @override
  String get allowNote => 'Not (isteğe bağlı)';

  @override
  String get exceptionPatternsTitle => 'Birden fazla bulgu için istisnalar';

  @override
  String get exceptionPatternsHint =>
      'Birçok host\'ta beklenen aynı şey için tek karar. Kapsadığı her şey, bitene kadar şimdi ve sonra kabul edilir. Bu sürede kimseye bildirilmez.';

  @override
  String get exceptionPatternsFromFinding => 'Tüm host\'larda kabul et…';

  @override
  String get exceptionPatternsAdd => 'İstisna ekle';

  @override
  String exceptionPatternsFormIntro(int count) {
    return 'Neyin, nerede beklendiğini söyleyin. Bitişi olmayan istisna yoktur; en çok $count gün sürer.';
  }

  @override
  String get exceptionPatternsRuleHint =>
      'Bir kural seçin. * herhangi bir metin yerine geçer.';

  @override
  String get exceptionPatternsRuleShort =>
      'Bir kural adı yazın; tek başına * yetmez.';

  @override
  String get exceptionPatternsItem => 'Ne hakkında';

  @override
  String get exceptionPatternsItemHint =>
      'Bulguda yazıldığı gibi. * herhangi bir metin yerine geçer; boş bırakılırsa kuralın bulduğu her şey.';

  @override
  String get exceptionPatternsAnything => 'kuralın bulduğu her şey';

  @override
  String exceptionPatternsPreview(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count açık bulgu kabul edilir.',
      one: '$count açık bulgu kabul edilir.',
    );
    return '$_temp0';
  }

  @override
  String get exceptionPatternsWide =>
      'Bu, bir kuralı kapatmaya yakındır: gerçek bir saldırı da kabul edilir. Mümkünse neyin beklendiğini daha açık yazın. Bu istisna kanallarınıza bildirilir.';

  @override
  String get exceptionPatternsSave => 'Kabul et';

  @override
  String exceptionPatternsAccepted(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Kaydedildi. $count açık bulgu kabul edildi.',
      one: 'Kaydedildi. $count açık bulgu kabul edildi.',
    );
    return '$_temp0';
  }

  @override
  String get exceptionPatternsEmpty => 'Böyle bir istisna yok.';

  @override
  String get exceptionPatternsEmptyEnded => 'Biten böyle bir istisna yok.';

  @override
  String exceptionPatternsCovers(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count bulguyu kapsıyor',
      one: '$count bulguyu kapsıyor',
    );
    return '$_temp0';
  }

  @override
  String get exceptionPatternsLastUsed => 'Son kullanım';

  @override
  String get exceptionPatternsEnd => 'Bitir';

  @override
  String get exceptionPatternsConfirmEnd => 'Bitir, bulgularını yeniden aç';

  @override
  String get portsTitle => 'Bilinen dinleyen portlar';

  @override
  String get portsHint =>
      'Başka makinelerin erişebildiği ve bildirilmeyen portlar: host\'ta ilk 7 günde vardı ya da bir kişi beklendiğini söyledi. Buraya ait olmayanı kaldırın.';

  @override
  String get portsState => 'Durum';

  @override
  String get portsAll => 'Tümü';

  @override
  String get portsStatesExpected => 'Beklenen';

  @override
  String get portsStatesLearned => 'Öğrenilen';

  @override
  String get portsStatesReported => 'Bildirilen';

  @override
  String get portsSearch => 'Port, program ya da host';

  @override
  String get portsAdd => 'Beklenen port ekle';

  @override
  String get portsPort => 'Port';

  @override
  String get portsPortHint =>
      '0, bu programın 32767\'nin üstündeki bütün portlarıdır.';

  @override
  String get portsProtocol => 'Protokol';

  @override
  String get portsProgram => 'Program';

  @override
  String get portsProgramHint => 'Tam yolu ya da container için image:ad.';

  @override
  String get portsUnknownProgram => 'bilinmeyen program';

  @override
  String get portsEmpty => 'Burada henüz port yok.';

  @override
  String get portsRemove => 'Kaldır';

  @override
  String get portsConfirmRemove => 'Kaldır; bulgu olur';

  @override
  String get portsConfirmRemoveAll => 'Kaldır; öğrenen host\'larda kalır';

  @override
  String get securityImportTitle => 'Başka bir araçtan aktar';

  @override
  String get securityImportHint =>
      'İstisnaları, beklenen girişleri, bağlantıları ve portları, yem hesapları ve notları tek bir JSON dosyasından alır. Önce ne olacağını görürsünüz; siz onaylamadan hiçbir şey kaydedilmez.';

  @override
  String get securityImportExample => 'Dosya nasıl görünür';

  @override
  String get securityImportExampleHint =>
      'Her liste boş bırakılabilir. host, bir host\'un adıdır; yoksa kayıt tüm host\'lar için geçerlidir. Bir istisna en çok 90 gün sürer.';

  @override
  String get securityImportFile => 'Dosya';

  @override
  String get securityImportText => 'Ya da buraya yapıştırın';

  @override
  String get securityImportProblemsNotJson => 'Bu geçerli bir JSON değil.';

  @override
  String get securityImportProblemsOtherFormat =>
      'Bu bir openlog aktarma dosyası değil: format, openlog-security-import olmalı.';

  @override
  String get securityImportCheck => 'Dosyayı kontrol et';

  @override
  String get securityImportSave => 'Bu kayıtları kaydet';

  @override
  String get securityImportPreview =>
      'Henüz hiçbir şey kaydedilmedi. Alınacak kayıtlar:';

  @override
  String get securityImportSaved => 'Kaydedildi:';

  @override
  String get securityImportNothing => 'Dosyada alınabilecek bir şey yok.';

  @override
  String get securityImportListsExceptions => 'İstisnalar';

  @override
  String get securityImportListsExpected => 'Beklenen girişler ve sudo';

  @override
  String get securityImportListsOutbound => 'İzinli bağlantılar';

  @override
  String get securityImportListsPorts => 'Beklenen portlar';

  @override
  String get securityImportListsDecoyUsers => 'Yem SSH hesapları';

  @override
  String get securityImportListsNotes => 'İnceleme notları';

  @override
  String securityImportWouldAccept(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count açık bulgu kabul edilir.',
      one: '$count açık bulgu kabul edilir.',
    );
    return '$_temp0';
  }

  @override
  String securityImportAccepted(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count açık bulgu kabul edildi.',
      one: '$count açık bulgu kabul edildi.',
    );
    return '$_temp0';
  }

  @override
  String securityImportWrong(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count kayıt hatalı ve alınmıyor:',
      one: '$count kayıt hatalı ve alınmıyor:',
    );
    return '$_temp0';
  }

  @override
  String securityImportEntry(String list, int number) {
    return '$list, $number. kayıt';
  }

  @override
  String get findingSettingsDigestDaily => 'Yeni bir şey yokken de gönder';

  @override
  String get findingSettingsDigestDailyHint =>
      'O zaman özetin gelmediği gün, openlog\'da ya da kanalda bir sorun olduğunu gösterir.';

  @override
  String get findingSettingsLanguage => 'Mesajların dili';

  @override
  String get findingSettingsLanguageHint =>
      'Güvenlik mesajlarının ve Telegram botunun cevaplarının dili. Kanalın ayrı bir dili olabilir; onu kanalda seçin.';

  @override
  String get findingSettingsLanguageLabel => 'Dil';

  @override
  String get findingSettingsLanguageOrg => 'Organizasyonun dili';

  @override
  String get findingSettingsDecoys => 'Yem SSH hesapları';

  @override
  String get findingSettingsDecoysHint =>
      'Hiçbir host\'ta olmayan bir hesap adı düşünün ve yalnız bir saldırganın okuyacağı yere bırakın: eski bir ~/.ssh/config ya da bir script. Bu adla girmeyi deneyen hemen bildirilir. Hesabı açmayın. Host\'ların sistem logu gerekir.';

  @override
  String get findingSettingsDecoyNames => 'Hesap adları';

  @override
  String get findingSettingsDecoyNamesHint =>
      'Her satıra bir tane, en çok 20. admin ya da backup gibi herkesin denediği adlar kabul edilmez.';

  @override
  String get findingSettingsLogKeep => 'Giriş logları ne kadar saklanır';

  @override
  String get findingSettingsLogKeepHint =>
      'Girişler, sudo ve hesaplarla ilgili satırlar diğer loglardan ayrı saklanır. Bunları Güvenlik logu sayfasında bulursunuz.';

  @override
  String get findingSettingsLogKeepDays => 'Gün';

  @override
  String get findingSettingsLogKeepDaysHint =>
      '14 ile 365 arası. Süre kısalırsa daha eski satırlar kalıcı olarak silinir.';

  @override
  String get findingSettingsFixTargets => 'Düzeltme hedefleri';

  @override
  String get findingSettingsFixTargetsHint =>
      'Bir bulgunun gecikmiş sayılmadan önce kaç gün açık kalabileceği. Bilgi düzeyindeki bulguların hedefi yoktur.';

  @override
  String get findingSettingsChannels => 'Bildirim kanalları';

  @override
  String get findingSettingsChannelsHint =>
      'Önce alarm yönlendirme kurallarına bakılır: bir kural bulguyla eşleşirse o kuralın kanalları kullanılır. Burada seçilen kanallar yalnızca hiçbir yönlendirme kuralı eşleşmediğinde kullanılır.';

  @override
  String get findingSettingsNoChannels =>
      'Henüz bildirim kanalı yok. Alarmlar, Kanallar bölümünden oluşturun.';

  @override
  String get findingSettingsNoneChosen =>
      'Kanal seçilmedi: eşleşen bir yönlendirme kuralı da yoksa hiçbir şey gönderilmez.';

  @override
  String get findingSettingsDigest => 'Günlük özet';

  @override
  String get findingSettingsDigestHint =>
      'Hemen gönderilmeyen her şey özeti bekler; özet kapalıysa gönderilmez. Özet, ilk hafta hangi kuralların hâlâ öğrendiğini de söyler.';

  @override
  String get findingSettingsDigestEnabled => 'Günlük özet gönder';

  @override
  String get findingSettingsDigestHour => 'Saat';

  @override
  String get findingSettingsTimezone => 'Saat dilimi';

  @override
  String get findingSettingsTimezoneHint =>
      'Güvenlik mesajlarındaki saatler de bu dilimde yazılır.';

  @override
  String get outboundLearnedCounts =>
      'Host\'un ilk 7 günde bağlandığı yerler izinli sayılsın';

  @override
  String get outboundLearnedCountsHint =>
      'Kapatırsanız yalnız sizin izin verdikleriniz geçerli olur. Liste tamamlanana kadar çok bulgu gelir.';

  @override
  String get securityTabCoverage => 'Kapsam';

  @override
  String get securityTabLog => 'Güvenlik logu';

  @override
  String get settingsUnsaved => 'Kaydedilmemiş değişiklikler var.';

  @override
  String get unsavedStay => 'Düzenlemeye devam et';

  @override
  String get unsavedLeaveTitle => 'Kaydetmeden çıkılsın mı?';

  @override
  String get unsavedLeaveBody => 'Burada yaptığınız değişiklikler kaybolur.';

  @override
  String get unsavedLeave => 'Çık';

  @override
  String get findingSettingsTitle => 'Mesajlar ve süreler';

  @override
  String get findingSettingsIntro =>
      'Kime, ne zaman ve hangi dilde haber verileceği; yem hesaplar, giriş loglarının ne kadar saklandığı ve bir bulgunun ne zamana kadar düzeltileceği.';

  @override
  String findingSettingsDaysFor(String severity) {
    return '$severity (gün)';
  }

  @override
  String get coverageMissing => 'Eksik';

  @override
  String channelLanguage(String language) {
    return 'Mesaj dili: $language';
  }

  @override
  String learningWithoutLog(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other:
          'Agent\'ı olan $count host sistem logu göndermiyor. Oradaki girişler ve sudo görülemez.',
    );
    return '$_temp0';
  }

  @override
  String get learningOpen => 'Öğrenilenleri gör';

  @override
  String get learningHostWithoutLog =>
      'Bu host sistem logu göndermiyor; girişler ve sudo ne öğrenilir ne bildirilir.';

  @override
  String learningUntil(String time) {
    return 'bitiş: $time';
  }

  @override
  String learningSince(String time) {
    return 'tamamlandı: $time';
  }

  @override
  String learningEndedAt(String time) {
    return 'bir kişi bitirdi: $time';
  }

  @override
  String learningOnHosts(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count host\'ta',
    );
    return '$_temp0';
  }

  @override
  String get learningStateStrict => 'Katı';

  @override
  String get learningStateSilent => 'Bildirmiyor';

  @override
  String get learningStateLearning => 'Öğreniyor';

  @override
  String get learningStateLearned => 'Etkin';

  @override
  String get learningStateWaiting => 'Bekliyor';

  @override
  String get learningStrictHint => 'Beklenmeyen her şeyi bildirir.';

  @override
  String get learningSilentHint => 'İzin listesinin alarmları kapalı.';

  @override
  String get learningLearnedHint => 'Her host\'ta yeni olanı bildirir.';

  @override
  String get learningWaitingHint =>
      'Bu kuralın okuduğu veriyi henüz hiçbir host göndermedi.';

  @override
  String get learningEndRule => 'Öğrenmeyi şimdi bitir';

  @override
  String get learningEndAll => 'Tüm kurallarda öğrenmeyi bitir';

  @override
  String get learningEndHost => 'Burada öğrenmeyi bitir';

  @override
  String get learningEndTitle => 'Öğrenme bitirilsin mi?';

  @override
  String get learningEndBody =>
      'Şimdiye kadar görülen normal sayılır; zaten içeride olan birinin yaptıkları da. Bundan sonra yeni olan her şey bildirilir. Önce öğrenilenlere bakın.';

  @override
  String get learningEndConfirm => 'Yeni olan her şeyi bildir';

  @override
  String get learningStrict => 'Katı kip';

  @override
  String learningHosts(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count host öğreniyor',
    );
    return '$_temp0';
  }

  @override
  String get learningLearned => 'Öğrenilenler';

  @override
  String get learningLearnedIntro =>
      'Kuralın bildiği ve bildirmediği şeyler. Buraya ait olmayanı kaldırın: bir daha görüldüğünde bildirilir.';

  @override
  String get learningNoLearned => 'Burada henüz bir şey öğrenilmedi.';

  @override
  String get learningSearch => 'Kullanıcı, adres, program ya da host';

  @override
  String get learningUnknownUser => 'kullanıcı kaydedilmemiş';

  @override
  String get learningWasReported => 'Yeniyken bildirildi';

  @override
  String get learningIsExpected => 'Beklenen';

  @override
  String learningSeen(String first, String last) {
    return '$first – $last';
  }

  @override
  String learningTimes(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count kez',
    );
    return '$_temp0';
  }

  @override
  String get learningRemove => 'Kaldır';

  @override
  String get learningRemoveTitle => 'Yine bildirilsin mi?';

  @override
  String get learningRemoveBody => 'Bir daha görüldüğünde bildirilir.';

  @override
  String get expectedTitle => 'Bekledikleriniz';

  @override
  String get expectedIntro =>
      'Bunlar hiçbir zaman yeni ya da beklenmeyen diye bildirilmez. Diğer kurallar bunlara da bakar.';

  @override
  String get expectedEmpty => 'Kayıt yok.';

  @override
  String get expectedActive => 'Geçerli';

  @override
  String get expectedEnded => 'Bitmiş';

  @override
  String get expectedNoEnd => 'Süresiz';

  @override
  String get expectedAddLogin => 'Giriş ekle';

  @override
  String get expectedAddSudo => 'Sudo kullanımı ekle';

  @override
  String get expectedThis => 'Bu bekleniyor';

  @override
  String get expectedMark => 'Beklenen olarak işaretle';

  @override
  String get expectedFormIntro =>
      'Bunun ne kadarını kapsadığını söyleyin. Girdiğiniz artık bildirilmez ve kapsadığı açık bulgular kapatılır.';

  @override
  String get expectedUser => 'Kullanıcı';

  @override
  String get expectedNetwork => 'Adres ya da ağ';

  @override
  String get expectedNetworkHint =>
      '192.0.2.7 ya da 192.0.2.0/24 gibi. Boş bırakılırsa hepsi.';

  @override
  String get expectedAnyHint => 'Boş bırakılırsa hepsi.';

  @override
  String get expectedTarget => 'Hangi kullanıcı olarak';

  @override
  String get expectedCommand => 'Komut';

  @override
  String get expectedCommandHint =>
      'Yoluyla birlikte komutun tamamı, örneğin /usr/bin/apt-get *. * herhangi bir metindir. Boş bırakılırsa her komut.';

  @override
  String expectedWider(String network) {
    return '$network kullan';
  }

  @override
  String get expectedEveryCommand => 'Her komut';

  @override
  String get expectedHost => 'Host';

  @override
  String get expectedAllHosts => 'Tüm host\'lar';

  @override
  String get expectedUntil => 'Bitiş';

  @override
  String get vulnCovered => 'Kontrol edildi.';

  @override
  String get vulnPartlyCovered => 'Kısmen kontrol edildi.';

  @override
  String get vulnNotCovered => 'Kapsam dışı.';

  @override
  String vulnFixedOnly(String release) {
    return '$release beslemesi yalnızca düzeltmesi olan açıkları listeler. Düzeltmesi olmayanlar burada görünmez.';
  }

  @override
  String get vulnUnnamedOs => 'bilinmeyen sistem';

  @override
  String vulnCoverageSummary(int all, int not, int partial) {
    return '$all sunucudan $not tanesi kapsam dışı, $partial tanesi kısmen kontrol edildi';
  }

  @override
  String vulnCoverageHosts(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count sunucu',
    );
    return '$_temp0';
  }

  @override
  String get vulnReasonNotChecked =>
      'Bu sunucu henüz kontrol edilmedi. Bir sonraki eşleştirmede kontrol edilecek.';

  @override
  String get vulnReasonNoPackages =>
      'Son envanter snapshot\'ında paket listesi yok, bu yüzden hiçbir şey karşılaştırılamadı.';

  @override
  String get vulnReasonUnknownOs =>
      'Sunucu hangi işletim sistemini çalıştırdığını bildirmiyor.';

  @override
  String vulnReasonUnsupportedOs(String os) {
    return 'Beslemede $os için güvenlik duyurusu yok. Paketlerinde openlog\'un göremediği bilinen açıklar olabilir.';
  }

  @override
  String vulnReasonNoAdvisories(String release) {
    return '$release için saklanan güvenlik duyurusu yok. Besleme hiç okunmadı ya da bu sürümü içermiyor.';
  }

  @override
  String vulnReasonIncompleteFeed(String release) {
    return '$release beslemesinde dağıtımın güvenlik duyurularının bir kısmı eksik, bu yüzden burada bazı açıklar görünmez.';
  }

  @override
  String get vulnReasonOldAgent =>
      'Bu sunucudaki agent, güvenlik duyurularının adlandırdığı kaynak paketleri bildirmek için çok eski. Yalnızca adı kaynağıyla aynı olan paketler kontrol edilir; agent\'ı güncelleyin.';

  @override
  String vulnFixSubscription(String name, String version) {
    return '$version sürümünde düzeltildi, yalnızca $name aboneleri için';
  }

  @override
  String get vulnFixWont => 'Dağıtım bunu düzeltmeyecek';

  @override
  String get vulnFixNone => 'Yayınlanmış düzeltme yok';

  @override
  String vulnNeedsSubscription(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count sunucu düzeltmeyi yalnızca abonelikle alabilir.',
    );
    return '$_temp0';
  }

  @override
  String get securityScannerTitle => 'openlog-scanner';

  @override
  String get securityScannerOff =>
      'Tarama kapalı. Ayarlar altında açıp hedef ekleyebilirsiniz.';

  @override
  String get securityScannerNone =>
      'Henüz tarayıcı yok. Ayarlar sekmesinden kurun.';

  @override
  String get securityScannerStarting => 'Başlıyor';

  @override
  String get securityScannerRevoked => 'Anahtarı iptal edildi';

  @override
  String get securityScannerRevokedHint =>
      'Artık iş isteyemez. Ayarlar sekmesinden kaldırın.';

  @override
  String securityScannerPending(String time) {
    return 'Yeni bir tarayıcı için bir kod bekliyor. Son geçerlilik: $time.';
  }

  @override
  String securityScannerScansOff(String names) {
    return 'Kapatılan taramalar: $names';
  }

  @override
  String securityScannerToken(String email) {
    return 'GitHub token\'ını kaydeden: $email';
  }

  @override
  String get securityScannerTokenUnreadable =>
      'openlog kayıtlı GitHub token\'ını okuyamıyor. Ayarlar sekmesinden yeniden girin.';

  @override
  String securityScannerEnvironment(String names) {
    return 'Konsoldan önce ortam değişkenlerinden alınanlar: $names';
  }

  @override
  String securityScannerWindow(String end, String start, String zone) {
    return 'Taramalar $start ile $end arasında ($zone)';
  }

  @override
  String get securityScannerReady => 'Hazır';

  @override
  String get securityScannerPaused => 'Bekliyor';

  @override
  String get securityScannerAway => 'Veri gelmiyor';

  @override
  String securityScannerNotReady(String names) {
    return 'Hazır değil: $names';
  }

  @override
  String get securityScannerNoEngine =>
      'Başlayamaz: bağlı tarayıcıların hiçbiri bunu yapamıyor. OpenVAS ayrıca kurulur.';

  @override
  String get securityScannerTargets => 'Hedefler';

  @override
  String get securityScannerNoTargets =>
      'Henüz hedef yok. Ayarlar altında ekleyebilirsiniz.';

  @override
  String get securityScannerUnproven => 'Alan adı kanıtlanmadı';

  @override
  String get securityScannerTargetOff => 'Kapalı';

  @override
  String get securityScannerNeverRan => 'Henüz taranmadı';

  @override
  String get securityScannerJobs => 'Son çalışmalar';

  @override
  String get securityScannerNoJobs => 'Henüz hiçbir şey taranmadı.';

  @override
  String get securityScannerMore => 'Daha fazla göster';

  @override
  String securityScannerRunning(int percent) {
    return 'Çalışıyor, %$percent';
  }

  @override
  String securityScannerFindings(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count bulgu',
      one: '$count bulgu',
    );
    return '$_temp0';
  }

  @override
  String get securityScannerStop => 'Durdur';

  @override
  String get securityScannerStopTitle => 'Bu tarama durdurulsun mu?';

  @override
  String get securityScannerStopBody =>
      'Şimdiye kadar bulunanlar saklanır. Durdurulan tarama yarım sayılır ve hiçbir bulguyu kapatmaz.';

  @override
  String get securityScannerStopping => 'Durduruluyor';

  @override
  String securityScannerSuppressed(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Kendi yol açtığı $count log satırı',
      one: 'Kendi yol açtığı $count log satırı',
    );
    return '$_temp0';
  }

  @override
  String get securityScannerSuppressedHint =>
      'Sunucunun logunda bu taramanın yol açtığı, bu yüzden bulgu olarak bildirilmeyen satırlar. Başarılı bir giriş her zaman bildirilir.';

  @override
  String get securityScanOpenvas => 'Ağ servisleri (OpenVAS)';

  @override
  String get securityScanNuclei => 'Web yüzeyi (Nuclei)';

  @override
  String get securityScanDomain => 'E-posta ve sertifika kayıtları';

  @override
  String get securityScanTrivy => 'Image paketleri (Trivy)';

  @override
  String get securityScanGithub => 'GitHub denetimi';

  @override
  String get exposureTitle => 'İnternetten erişilen portlar';

  @override
  String exposureHint(String url) {
    return 'openlog, hostlarınızın her public adresini günde bir kez herkese açık bir dizine ($url) sorar. Yalnız adres gönderilir; openlog kendisi hiçbir yere bağlanmaz.';
  }

  @override
  String get exposureNone =>
      'Hiçbir hostunuz henüz public adres bildirmedi. Router arkasındaki hostlar yalnız özel adreslerini bilir; public adresi aşağıya girin.';

  @override
  String get exposureEntered => 'Elle girildi';

  @override
  String get exposureNotYet => 'Henüz sorulmadı';

  @override
  String get exposureClosed => 'Açık port görülmedi';

  @override
  String get exposureCdn => 'CDN arkasında: portlar CDN\'in';

  @override
  String exposureAnswered(String time) {
    return 'Cevap tarihi: $time';
  }

  @override
  String get exposureSettings => 'Ayarlar';

  @override
  String get exposureEnabled => 'Hostlarımın public adreslerini sor';

  @override
  String get exposureNotAllowed =>
      'Bu sunucuda kapatılmış (OPENLOG_SECURITY_EXPOSURE_URL ya da OPENLOG_SECURITY_ADDRESS_LOOKUPS).';

  @override
  String get exposureAllowedPorts => 'İzinli portlar';

  @override
  String get exposureAllowedPortsHint =>
      'Bilerek açık olan portlar. Açık olan diğer her port bulgudur.';

  @override
  String get exposureBadPorts =>
      '1 ile 65535 arasında portlar girin, virgülle ayırın.';

  @override
  String get exposureAddresses => 'Diğer public adresler';

  @override
  String get exposureAddressesHint =>
      'Sunucularınızın önündeki router\'ın adresi gibi. Yalnız size ait olanlar.';

  @override
  String get exposureSave => 'Kaydet';

  @override
  String get exposureSaved => 'Kaydedildi.';

  @override
  String get exposureNotSaved => 'Kaydedilemedi. Yeniden deneyin.';

  @override
  String get securityScannerTemplatesOff =>
      'Yeni Nuclei şablonları indirilmiyor.';

  @override
  String get securityScannerOthers => 'Tarayıcı ve kapsam başına son çalışma';

  @override
  String get roleSecurityReader => 'Güvenlik okuyucu';

  @override
  String get roleSecurityReaderHint =>
      'Viewer\'ın okuduklarını ve güvenlik bulgularını okur, hiçbir şeyi değiştirmez.';

  @override
  String get roleScanner => 'Zafiyet tarayıcı';

  @override
  String get roleScannerHint =>
      'Yalnızca openlog-scanner için: sırası gelen taramayı alır ve sonucunu gönderir.';

  @override
  String get changesUnusualFirst => 'Önce olağan dışı olanlar';

  @override
  String get changeDuringDeployment => 'Deploy sırasında';

  @override
  String get changeDuringDeploymentHint =>
      'Bir sürüm bunu genellikle değiştirir ve yakınında bir deploy vardı; bu yüzden diğerlerinden sonra sıralanır. Bu kanıt değildir: trace gönderebilen herkes bir deployment gösterebilir.';

  @override
  String get securityDeploymentHint =>
      'Bu bulgunun bildirdiği her değişiklik bir deploy\'un yakınında oldu. Aynı önemdeki diğer bulgulardan sonra sıralanır; önemi, düzeltme hedefi ve bildirimleri aynıdır. Deployment, trace\'lerin söylediğidir, kanıt değildir.';

  @override
  String get attacksTitle => 'Saldırılar';

  @override
  String get attackOne => 'Saldırı';

  @override
  String get attacksIntro =>
      'Birbirine ait bulgular: aynı genel adresi ya da dosyayı, tek host üzerinde aynı kullanıcıyı ya da programı paylaşırlar ve aralarında en çok iki saat vardır.';

  @override
  String get attacksEmpty =>
      'Saldırı yok. Tek başına bir bulgu saldırı sayılmaz.';

  @override
  String get attacksNotLoaded => 'Saldırılar yüklenemedi.';

  @override
  String get attacksAll => 'Çözülenleri de göster';

  @override
  String get attackPartOf => 'Bu bulgu bir saldırının parçası.';

  @override
  String get attackOpen => 'Saldırıyı aç';

  @override
  String attackOpenOf(int open, int total) {
    return '$total bulgunun $open tanesi açık';
  }

  @override
  String attackRaised(String reasons) {
    return 'En ciddi bulgusundan bir seviye yüksek: $reasons.';
  }

  @override
  String get attackRaisedHosts => 'birden çok host\'ta';

  @override
  String get attackRaisedPhases =>
      'erişim, çalıştırma ve ağ adımlarından birkaçını birleştiriyor';

  @override
  String get attackAcknowledge => 'Tümünü üstlen';

  @override
  String get attackResolve => 'Tümünü çöz';

  @override
  String get attackResolveTitle => 'Bu saldırının bütün bulguları çözülsün mü?';

  @override
  String get attackReopen => 'Tümünü yeniden aç';

  @override
  String get attackTimeline => 'Zaman çizelgesi';

  @override
  String get attackTimelineHint =>
      'Bulguların sakladığı örnekler, eskiden yeniye. Bir bulgu en çok 10 örnek saklar; olan her şey burada değildir.';

  @override
  String get attackPhaseAccess => 'Erişim';

  @override
  String get attackPhaseExecution => 'Çalıştırma';

  @override
  String get attackPhaseNetwork => 'Ağ';

  @override
  String get contextTitle => 'Açıldığı andaki bilgiler';

  @override
  String get contextSomeContainer => 'Evet, hangisi olduğu bilinmiyor';

  @override
  String get contextProcess => 'Program';

  @override
  String get contextCommand => 'Komut';

  @override
  String get contextParent => 'Başlatan';

  @override
  String get contextKnownExploited => 'Saldırılarda kullanılıyor (CISA KEV)';

  @override
  String get contextChain => 'Program ve üst süreçleri';

  @override
  String get contextPid => 'Süreç ID';

  @override
  String get contextParentPid => 'Üst süreç ID';

  @override
  String get contextDirectory => 'Dizin';

  @override
  String get contextUser => 'Kullanıcı';

  @override
  String get contextTargetUser => 'Yetkisiyle çalıştığı kullanıcı';

  @override
  String get contextLoginUser => 'Giriş yapan kullanıcı';

  @override
  String get contextLoginMethod => 'Giriş yöntemi';

  @override
  String get contextLoginAddress => 'Son SSH girişinin adresi';

  @override
  String get contextLoginAt => 'Son SSH girişi';

  @override
  String get contextLoginOthers => 'Aynı kullanıcının diğer adresleri';

  @override
  String get contextContainer => 'Container';

  @override
  String get contextImage => 'Image';

  @override
  String get contextUnit => 'systemd birimi';

  @override
  String get contextRemoteAddress => 'Uzak adres';

  @override
  String get contextRemotePort => 'Uzak port';

  @override
  String get contextFile => 'Dosya';

  @override
  String get contextFileOwner => 'Dosyanın sahibi';

  @override
  String get contextPackage => 'Paket';

  @override
  String get addressTitle => 'Adresler';

  @override
  String get addressKindC2 => 'Zararlı yazılım yönetiyor';

  @override
  String get addressKindHijacked => 'Suç ağı';

  @override
  String get addressKindTor => 'Tor çıkışı';

  @override
  String get addressNotPublic => 'Genel adres değil';

  @override
  String addressOwnHost(String name) {
    return 'Kendi host\'unuz: $name';
  }

  @override
  String addressReport(int score, int reports) {
    return 'AbuseIPDB puanı 100 üzerinden $score, 90 günde $reports bildirim';
  }

  @override
  String get addressNothing => 'Hakkında bir şey bilinmiyor ya da sorulmadı.';

  @override
  String get timelineTitle => 'Bu bulgunun çevresi';

  @override
  String get timelineHint =>
      'Aynı sunucu, servis veya adres hakkında o sırada openlog\'un bildikleri. Açılması denetim kaydına yazılır.';

  @override
  String get timelineShow => 'Zaman çizelgesini göster';

  @override
  String get timelineWindow => 'Öncesi ve sonrası';

  @override
  String get timelineWindow15m => '15 dakika';

  @override
  String get timelineWindow1h => '1 saat';

  @override
  String get timelineWindow6h => '6 saat';

  @override
  String get timelineWindow24h => '24 saat';

  @override
  String get timelineCorrelation =>
      'Bu olaylar zaman olarak yakın. Bu bir korelasyondur: buradaki hiçbir şey birinin diğerine neden olduğunu söylemez.';

  @override
  String timelineAddresses(String addresses) {
    return 'Ayrıca aranan adresler: $addresses';
  }

  @override
  String timelineFailed(String source, String message) {
    return '$source okunamadı, bazı olaylar eksik olabilir: $message';
  }

  @override
  String timelineCut(String sources) {
    return 'Çok fazla olay olduğu için yalnızca bir kısmı gösteriliyor: $sources';
  }

  @override
  String timelineMissing(String sources) {
    return 'Burada kaydedilmiyor: $sources';
  }

  @override
  String get timelineTruncated =>
      'Yalnızca bulguya en yakın olaylar gösteriliyor.';

  @override
  String get timelineEmpty =>
      'Bu sürede hiçbir şey kaydedilmemiş. Trace\'ler, loglar ve değişiklikler yalnızca belirli bir süre saklanır.';

  @override
  String timelineBetween(String from, String to) {
    return '$from ile $to arasında';
  }

  @override
  String timelineTimes(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count kez',
      one: '$count kez',
    );
    return '$_temp0';
  }

  @override
  String timelineService(String name) {
    return 'Servis: $name';
  }

  @override
  String timelineAddress(String address) {
    return '$address adresinden';
  }

  @override
  String get timelineNewError => 'Yeni';

  @override
  String get timelineOpenTrace => 'Trace\'i aç';

  @override
  String get timelineOpenFinding => 'Bulguyu aç';

  @override
  String get timelineSourceFindings => 'Bulgular';

  @override
  String get timelineSourceRequests => 'İstekler';

  @override
  String get timelineSourceErrors => 'Hatalar';

  @override
  String get timelineSourceLogins => 'Girişler';

  @override
  String get timelineSourceChanges => 'Değişiklikler';

  @override
  String get timelineSourceDeployments => 'Deploy\'lar';

  @override
  String get timelineSourceHostEvents => 'Süreçler ve bağlantılar';

  @override
  String get timelineRelationThis => 'Bu bulgu';

  @override
  String get timelineRelationSubject => 'Aynı konu';

  @override
  String get timelineRelationHost => 'Aynı sunucu';

  @override
  String get timelineRelationService => 'Aynı servis';

  @override
  String get timelineRelationAddress => 'Aynı adres';

  @override
  String get timelineTypeFinding => 'Bulgu';

  @override
  String get timelineTypeFindingOpened => 'Bulgu açıldı';

  @override
  String get timelineTypeFindingResolved => 'Bulgu çözüldü';

  @override
  String get timelineTypeProbe => 'Yoklama istekleri';

  @override
  String get timelineTypeStatusBurst =>
      'Çok sayıda reddedilen veya başarısız istek';

  @override
  String get timelineTypeNewRoute => 'Önceki hafta kullanılmayan route';

  @override
  String get timelineTypeAddressRequests => 'Adresten gelen istekler';

  @override
  String get timelineTypeError => 'Hata';

  @override
  String get timelineTypeLoginOk => 'SSH girişi';

  @override
  String get timelineTypeLoginFailed => 'Başarısız SSH girişleri';

  @override
  String get timelineTypeInventoryChange => 'Envanter değişikliği';

  @override
  String get timelineTypeDeployment => 'Deploy';

  @override
  String get timelineTypeProcess => 'Süreç başladı';

  @override
  String get timelineTypeConnection => 'Bağlantı açıldı';

  @override
  String get timelineTypeFile => 'Dosya değişti';

  @override
  String get timelineDetailRule => 'Kural';

  @override
  String get timelineDetailSource => 'Kaynak';

  @override
  String get timelineDetailStatus => 'Durum';

  @override
  String get timelineDetailAnswered => 'Başarıyla yanıtlanan';

  @override
  String get timelineDetailTool => 'Araç';

  @override
  String get timelineDetailRefused => 'Reddedilen veya başarısız';

  @override
  String get timelineDetailErrorType => 'Hata türü';

  @override
  String get timelineDetailUser => 'Kullanıcı';

  @override
  String get timelineDetailCategory => 'Kategori';

  @override
  String get timelineDetailKind => 'Değişiklik';

  @override
  String get timelineDetailPackage => 'Paket';

  @override
  String get timelineDetailPrevious => 'Önceki';

  @override
  String get timelineDetailEnvironment => 'Ortam';

  @override
  String get serviceTabLibraries => 'Kütüphaneler';

  @override
  String get appVulnsTitle => 'Uygulamaların kütüphaneleri';

  @override
  String get appVulnsHint =>
      'Önce düzeltilmesi gereken en üsttedir: sahada istismar edilen, sonra kullanımda olan, sonra önem. “Kurulu”, hiçbir agent\'ın onu kullanımda görmediği anlamına gelir, kullanılmadığı anlamına değil.';

  @override
  String get appVulnsLoaded => 'Kullanımda';

  @override
  String get appVulnsInstalled => 'Kurulu';

  @override
  String get appVulnsNoFix => 'Düzeltilmiş bir sürüm bilinmiyor.';

  @override
  String get appVulnsEmpty => 'Açığı bilinen kütüphane bulunamadı.';

  @override
  String get appVulnsEmptyHint =>
      'Bu yalnızca openlog agent\'ı kütüphanelerini bildiren uygulamalar için bir şey söyler: Node.js, Go, PHP (Composer) ve Python.';

  @override
  String get librariesVulnerable => 'Açığı olanlar';

  @override
  String get librariesAll => 'Tüm kütüphaneler';

  @override
  String librariesReported(int count, String when) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count bildirimden, en yenisi $when',
      one: '$count bildirimden, en yenisi $when',
    );
    return '$_temp0';
  }

  @override
  String get librariesTruncated =>
      'Bir liste alınabilecekten uzundu; bazı kütüphaneler burada eksik ve kontrol edilmedi.';

  @override
  String librariesUnmatched(String ecosystems) {
    return 'openlog\'da $ecosystems için güvenlik duyurusu yok; bu kütüphaneler kontrol edilmedi.';
  }

  @override
  String get librariesNone => 'Bu servis kütüphanelerini bildirmedi.';

  @override
  String get librariesNoneHint =>
      'Node.js, Go, PHP (Composer) ve Python için openlog agent\'ları onları her başlangıçta bir kez gönderir; agent\'ı güncelleyip uygulamayı yeniden başlatın.';

  @override
  String get librariesSearch => 'Kütüphane içerir';

  @override
  String get librariesNoMatch => 'Eşleşen kütüphane yok.';

  @override
  String librariesHosts(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count sunucu',
      one: '$count sunucu',
    );
    return '$_temp0';
  }

  @override
  String vulnWorkCount(int count) {
    return 'Şimdi yapılacak $count iş';
  }

  @override
  String get vulnWorkNone => 'Şimdi yapılacak iş yok';

  @override
  String get vulnWorkNoneChecked =>
      'Kontrol edilen sunucularda yapılacak iş yok';

  @override
  String get vulnWorkUnknown => 'Henüz kontrol eden olmadı';

  @override
  String vulnWorkNoneHint(String n) {
    return '$n açığın düzeltmesi bekleniyor.';
  }

  @override
  String vulnWorkChecked(int count) {
    return '$count sunucu kontrol edildi';
  }

  @override
  String vulnWorkVulns(String n) {
    return '$n CVE';
  }

  @override
  String get vulnWorkWaiting => 'Şimdilik iş değil';

  @override
  String get vulnWaitingNoFix => 'Düzeltmesi yok';

  @override
  String get vulnWaitingSubscription => 'Yalnızca abonelikle';

  @override
  String get vulnWaitingOldKernels => 'Eski kernel\'ler';

  @override
  String get vulnWaitingLow => 'Orta ve düşük';

  @override
  String get vulnWaitingNoFixHint =>
      'Dağıtım henüz düzeltme yayınlamadı. Yayınladığı anda burada iş olur.';

  @override
  String get vulnWaitingSubscriptionHint =>
      'Düzeltme var, ama yalnızca aboneler alabiliyor; örneğin Ubuntu Pro ile.';

  @override
  String get vulnWaitingOldKernelsHint =>
      'Kurulu olan ama çalışmayan kernel\'ler. Kaldırmak diskte de yer açar.';

  @override
  String get vulnWaitingLowHint =>
      'Düzeltmesi var; hiçbiri kritik, yüksek, istismar edilen ya da ağa açık değil. Olağan bir güncelleme bunları kapatır.';

  @override
  String vulnActionUpdate(String package) {
    return '$package güncelle';
  }

  @override
  String get vulnActionReboot => 'Reboot et';

  @override
  String get vulnActionUpdateReboot => 'Kernel\'i güncelle ve reboot et';

  @override
  String get vulnActionRemoveKernel => 'Eski kernel\'leri kaldır';

  @override
  String vulnActionSubscription(String package, String subscription) {
    return '$package: $subscription gerekiyor';
  }

  @override
  String vulnActionNoFix(String package) {
    return '$package: düzeltmesi yok, erişimi kısıtla';
  }

  @override
  String vulnExplainUpdate(String to) {
    return '$to sürümünü kurmak buradaki açıkların hepsini kapatır.';
  }

  @override
  String vulnExplainReboot(String to, String from) {
    return 'Düzeltilmiş kernel $to kurulu, ama hâlâ $from çalışıyor. Eksik olan yalnızca reboot.';
  }

  @override
  String vulnExplainUpdateReboot(String from) {
    return 'Çalışan kernel $from için düzeltme var, ama henüz kurulu değil. Reboot ile devreye girer.';
  }

  @override
  String get vulnExplainRemoveKernel =>
      'Bu açıklar yalnızca çalışmayan kernel\'lerde var. Sunucu onlardan biriyle açılmadıkça kimse kullanamaz.';

  @override
  String vulnExplainSubscription(
    String to,
    String subscription,
    String package,
  ) {
    return '$to düzeltmesi yalnızca $subscription abonelerine açık. O zamana kadar $package paketine erişimi kısıtlayın ya da riski kabul edin.';
  }

  @override
  String vulnExplainNoFix(String package) {
    return 'Dağıtımın $package için düzeltmesi yok. Erişimi kısıtlayın, gerekmeyen yerde kapatın ya da riski kabul edin.';
  }

  @override
  String vulnActionRemove(String packages) {
    return '$packages paketini kaldır';
  }

  @override
  String vulnExplainRemove(
    String package,
    String to,
    String packages,
    String from,
  ) {
    return 'Dağıtım $package $to sürümünü $packages olmadan derliyor; kurulu $from bu yüzden hiç güncelleme almaz. İlk komut yalnızca nelerin gideceğini gösterir. Listede ihtiyacınız olan bir şey varsa durun, yoksa ikincisini çalıştırın.';
  }

  @override
  String vulnNoteHeld(String packages) {
    return '$packages: hold\'da (sürümü sabitlenmiş). apt, hold\'daki bir paketi değiştirmeden önce sorar; olağan upgrade ise onu atlar. Onaylamadan önce neden hold\'a alındığını öğrenin.';
  }

  @override
  String vulnNoteNotOffered(String packages) {
    return '$packages: sunucu depolarını son okuduğunda düzeltme orada yoktu. Komut da bir şey bulamazsa güvenlik deposu orada tanımlı değildir ya da mirror geriden geliyordur.';
  }

  @override
  String vulnNoteNotOfferedVersion(String packages, String version) {
    return '$packages: sunucu depolarını son okuduğunda yalnızca $version vardı. Komut daha yenisini bulamazsa güvenlik deposu orada tanımlı değildir ya da mirror geriden geliyordur.';
  }

  @override
  String vulnNoteOthersFixed(String packages, String package) {
    return '$packages: $package kaynağının diğer paketlerinde düzeltme zaten var. Ya son güncelleme bunu atladı ve yukarıdaki komut getirir, ya da dağıtım bu paketi artık derlemiyor. Aşağıdaki ilk komutu çalıştırın: daha yeni sürüm göstermiyorsa paketi kaldırın. İkinci komut yalnızca nelerin gideceğini gösterir; listede ihtiyacınız olan bir şey varsa durun.';
  }

  @override
  String vulnNoteDropped(String packages) {
    return '$packages: dağıtım artık derlemiyor, bu yüzden yukarıdaki komutta yok. Aşağıdaki ilk komut yalnızca nelerin gideceğini gösterir. Listede ihtiyacınız olan bir şey varsa durun, yoksa ikincisini çalıştırın.';
  }

  @override
  String get vulnNoteCheck =>
      'Hiçbir şey güncellenmezse bu komut sunucunun depolarında ne olduğunu gösterir. Daha yeni sürüm yoksa düzeltme oraya henüz ulaşmamıştır ya da dağıtım paketi artık derlemiyordur. Daha yenisi varsa paket hold\'dadır ya da pin\'lenmiştir.';

  @override
  String get vulnNoteKeptBack =>
      'apt kernel\'i dışarıda bırakırsa: “kept back” çoğunlukla hold\'daki bir paket demektir ve bu komut onları listeler. “Deferred due to phasing”, Ubuntu\'nun güncellemeyi kademeli dağıttığı anlamına gelir; birkaç gün içinde kendiliğinden gelir.';

  @override
  String get vulnBlockedHeld => 'Hold\'da';

  @override
  String get vulnBlockedNotOffered => 'Sunucunun depolarında yok';

  @override
  String vulnBlockedNotOfferedVersion(String version) {
    return 'Sunucunun depolarında yalnızca $version var';
  }

  @override
  String get vulnBlockedOthersFixed =>
      'Kaynağın diğer paketlerinde düzeltme var';

  @override
  String get vulnBlockedDropped => 'Dağıtım artık derlemiyor: kaldırın';

  @override
  String vulnActionOther(String package) {
    return '$package: komutlara bakın';
  }

  @override
  String get vulnExplainOther =>
      'Uygulamanın bu sürümü bu tür bir işi henüz tanımıyor. Komutlar sunucudan gelir; çalıştırmadan önce ne yaptıklarını okuyun.';

  @override
  String vulnNoteHosts(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count sunucuda',
      one: '$count sunucuda',
    );
    return '$_temp0';
  }

  @override
  String get vulnWorkNeverRuns =>
      'openlog yalnızca okur. Komutu sunucuda siz çalıştırın.';

  @override
  String get vulnWorkCopy => 'Komutu kopyala';

  @override
  String get vulnWorkGone => 'Burada artık açık kalan bir şey yok.';

  @override
  String get vulnAllCves => 'Tüm CVE\'ler';

  @override
  String get vulnSearch => 'Paket veya CVE';

  @override
  String get navGroupInfrastructure => 'Altyapı';

  @override
  String get navGroupApplications => 'Uygulamalar';

  @override
  String get navGroupExplore => 'Keşfet';

  @override
  String get navGroupChecks => 'Kontroller';

  @override
  String get navGroupSecurity => 'Güvenlik';

  @override
  String get navGroupManage => 'Yönetim';

  @override
  String get navAlertRules => 'Alarm ayarları';

  @override
  String get navFindings => 'Bulgular';

  @override
  String navOpenIncidents(int count) {
    return '$count açık olay';
  }

  @override
  String incidentTitleAbove(String metric, String value, String limit) {
    return '$metric $value (sınır $limit)';
  }

  @override
  String incidentTitleChange(String signal, String value, String normal) {
    return '$signal $value ($normal)';
  }

  @override
  String get incidentWhatChanged => 'Grafiğe bak';

  @override
  String incidentTitleBelow(String metric, String value, String limit) {
    return '$metric $value (en az $limit olmalı)';
  }

  @override
  String get incidentMetricCpu => 'CPU';

  @override
  String get incidentMetricMemory => 'bellek';

  @override
  String get incidentMetricDisk => 'disk';

  @override
  String get incidentMetricErrorRate => 'hata oranı';

  @override
  String get incidentMetricThroughput => 'istek hızı';

  @override
  String get incidentMetricErrors => 'hata sayısı';

  @override
  String get incidentMetricAvg => 'ortalama süre';

  @override
  String get incidentMetricP95 => 'p95 süre';

  @override
  String get incidentMetricP99 => 'p99 süre';

  @override
  String incidentChart(String metric) {
    return '$metric ve sınırı';
  }

  @override
  String get incidentChartNone => 'Bu zaman için saklanan değerlendirme yok.';

  @override
  String get incidentOpenHost => 'Sunucuyu aç';

  @override
  String get incidentLogsThen => 'O andaki loglar';

  @override
  String get incidentChangesThen => 'Öncesindeki değişiklikler';

  @override
  String get securityBulkUndo => 'Geri al';

  @override
  String securityBulkUndone(int count) {
    return '$count bulgu eski hâline döndü.';
  }

  @override
  String get hostFindings => 'Açık bulgular';

  @override
  String get hostNoFindings => 'Bu sunucuda açık bulgu yok.';

  @override
  String hostAllFindings(int count) {
    return '$count açık bulgu';
  }

  @override
  String get hostNoSensor => 'Bu sunucuda güvenlik sensörü kurulu değil.';

  @override
  String get hostNoSensorHint =>
      'Yukarıdaki bulgular sistem logundan ve taramalardan gelir. Sensör ayrıca değişen SSH anahtarlarını, sudo kurallarını, servisleri ve cron işlerini, başlayan programları ve nereye bağlandıklarını görür. Web konsolundaki Veri ekle sayfasında yazan komutla kurulur.';

  @override
  String get invNetworkNeighbor => 'Ağ komşuları';

  @override
  String get securityScanDiscovery => 'Ağda kimler var';

  @override
  String get machinesTitle => 'Agent\'ı olmayan makineler';

  @override
  String get machinesIntro =>
      'Sunucularınız bu makineleri zaten tanıyor: komşu tablosunda ya da bir bağlantının öbür ucundalar. Agent\'ı veri gönderince kayıt kendiliğinden kapanır.';

  @override
  String machinesReporting(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Son 24 saatte $count sunucu komşularını bildirdi.',
    );
    return '$_temp0';
  }

  @override
  String get machinesSearch => 'Adres, ad ya da donanım adresi';

  @override
  String get machinesEmpty =>
      'Sunucularınızın tanıdığı her makinede agent var.';

  @override
  String get machinesEmptyFiltered => 'Eşleşen makine yok.';

  @override
  String get machinesNobodyLooks =>
      'Henüz hiçbir sunucu komşularını bildirmiyor. Bunun için Linux\'ta güncel infra agent gerekir.';

  @override
  String get machinesAlertNew => 'Yeni makineleri bulgu olarak bildir';

  @override
  String get machinesAlertNewHint =>
      'Önemi orta. İlk 7 günde ortaya çıkanlar bildirilmez.';

  @override
  String machinesLearning(String time) {
    return 'Öğrenme süresinin sonu: $time';
  }

  @override
  String machinesWithoutSensor(int count, int total) {
    return '$total Linux sunucusundan $count tanesinde güvenlik sensörü yok';
  }

  @override
  String get machineStateAll => 'Hepsi';

  @override
  String get machineStateNew => 'Yeni';

  @override
  String get machineStateInstall => 'Agent kurulacak';

  @override
  String get machineStateCannotInstall => 'Kurulamaz';

  @override
  String get machineStateNotOurs => 'Bizim değil';

  @override
  String get machineStateIgnored => 'Yok sayılıyor';

  @override
  String get machineStateClosed => 'Artık agent\'ı var';

  @override
  String get machineDecideCannotInstall => 'Agent kurulamaz';

  @override
  String get machineDecideIgnore => 'Bir tarihe kadar yok say';

  @override
  String get machineDecideNew => 'Kararı geri al';

  @override
  String machineDecide(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count makine için ne yapılsın?',
    );
    return '$_temp0';
  }

  @override
  String get machineChooseDate => 'Tarih seçin';

  @override
  String get machineReason => 'Not (isteğe bağlı)';

  @override
  String get machineReasonRequired => 'Neden kurulamıyor?';

  @override
  String get machineApply => 'Uygula';

  @override
  String get machineSystemNetworkDevice => 'Ağ cihazı';

  @override
  String get machineSystemPrinter => 'Yazıcı';

  @override
  String machineGuessPossible(String system) {
    return '$system olabilir';
  }

  @override
  String get machineGuessUnknown => 'Sistem türü bilinmiyor';

  @override
  String machineReasonSsh(String detail) {
    return 'SSH karşılaması: $detail';
  }

  @override
  String machineReasonTitle(String detail) {
    return 'Sayfasının adı: $detail';
  }

  @override
  String machineReasonPorts(String detail) {
    return 'Açık portlar: $detail';
  }

  @override
  String get machineReasonGateway => 'Bir sunucunun trafiği buradan geçiyor';

  @override
  String machinePageTitle(String title) {
    return 'Sayfa başlığı: $title';
  }

  @override
  String machineCertificate(String names) {
    return 'Sertifikadaki adlar: $names';
  }

  @override
  String machineAlsoAt(String addresses) {
    return 'Görüldüğü diğer adresler: $addresses';
  }

  @override
  String get machineRandomMac =>
      'uydurulmuş; telefonlar ve container\'lar böyle yapar';

  @override
  String machineSeenBy(String who) {
    return 'Gören: $who';
  }

  @override
  String machineScannerIn(String network) {
    return 'tarayıcı, $network ağında';
  }

  @override
  String machineMore(int count) {
    return 've $count tane daha';
  }

  @override
  String get machineViaNeighbor => 'aynı ağda';

  @override
  String get machineViaConnection => 'bağlantı';

  @override
  String get machineViaProbe => 'tarama';

  @override
  String get machineSortAddress => 'Adres';

  @override
  String get machineSortName => 'Ad';

  @override
  String get machineSortFirstSeen => 'İlk görülme';

  @override
  String get machineSortLastSeen => 'Son görülme';

  @override
  String machineIgnoredUntil(String time) {
    return '$time tarihine kadar yok sayılıyor';
  }

  @override
  String get machineInstallCommand => 'Kurulum komutunu web konsolunda göster';

  @override
  String get machineNoAgent => 'Bu tür sistem için openlog agent\'ı yok.';

  @override
  String get machineOpenHost => 'Sunucuyu aç';

  @override
  String get blockingTitle => 'Adres engelle';

  @override
  String get blockingBlockAddress => 'Adresi engelle';

  @override
  String get blockingBlock => 'Engelle';

  @override
  String get blockingRenew => 'Yenile';

  @override
  String get blockingIntro =>
      'Engel güvenlik duvarında uygulanır, hiçbir sunucuda değil. Süresi dolunca kendiliğinden kalkar.';

  @override
  String get blockingAddress => 'Adres';

  @override
  String get blockingDuration => 'Süre';

  @override
  String get blockingWhere => 'Güvenlik duvarları';

  @override
  String get blockingKindsFeed => 'Çekilen liste';

  @override
  String get blockingKindsPfsense => 'pfSense';

  @override
  String get blockingKindsCloudflare => 'Cloudflare';

  @override
  String get blockingFeedWaits =>
      'Çekilen liste: engel, güvenlik duvarı listeyi bir sonraki çekişinde başlar ve yine öyle biter.';

  @override
  String get blockingCode => 'İki adımlı giriş kodu';

  @override
  String get blockingNoFirewall =>
      'Tanımlı güvenlik duvarı yok, bu yüzden adres engellenemez.';

  @override
  String get blockingSetUp => 'Bir tane tanımlayın';

  @override
  String get blockingRefusedInvalid => 'Bu bir IP adresi değil.';

  @override
  String get blockingRefusedRange =>
      'Yalnız tek bir adres engellenebilir; aralık ya da liste olmaz.';

  @override
  String get blockingRefusedPrivate =>
      'Bu özel bir adres. Engel, internetteki adresler içindir.';

  @override
  String get blockingRefusedReserved => 'Bu adres özel kullanım için ayrılmış.';

  @override
  String get blockingRefusedProxy =>
      'Bu adres, birçok ziyaretçinin paylaştığı bir proxy\'ye ait. Engellenirse hepsi dışarıda kalır.';

  @override
  String get blockingRefusedDns =>
      'Bu genel bir DNS sunucusu. Engellenirse isim çözümleme bozulur.';

  @override
  String get blockingRefusedOwnHost => 'Bu adres sunucularınızdan birine ait.';

  @override
  String get blockingRefusedOwnDomain =>
      'Alan adlarınızdan biri bu adresi gösteriyor.';

  @override
  String get blockingRefusedOpenlog => 'Bu, openlog\'un kendi adresi.';

  @override
  String get blockingRefusedScanner => 'Bu, tarayıcınızın adresi.';

  @override
  String get blockingRefusedFirewall => 'Bu, güvenlik duvarının kendi adresi.';

  @override
  String get blockingRefusedYourself =>
      'Bu adresten bağlısınız; kendinizi dışarıda bırakırsınız.';

  @override
  String get blockingRefusedProtected =>
      'Bu adres korunan adresler listenizde.';

  @override
  String blockingHours(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count saat',
    );
    return '$_temp0';
  }

  @override
  String blockingDays(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count gün',
    );
    return '$_temp0';
  }

  @override
  String get firewallsTitle => 'Güvenlik duvarları';

  @override
  String get firewallsDescription =>
      'Bir bulgudaki adresi engelleyebileceğiniz yerler. openlog kendiliğinden hiçbir şey engellemez ve yalnız burada adını verdiğiniz listeyi değiştirir.';

  @override
  String get firewallsNone => 'Henüz yok. Engelleme kapalı.';

  @override
  String get firewallsAddKindFeed => 'Çekilen liste ekle';

  @override
  String get firewallsAddKindPfsense => 'pfSense ekle';

  @override
  String get firewallsAddKindCloudflare => 'Cloudflare ekle';

  @override
  String get firewallsAboutFeed =>
      'openlog engelli adresleri gizli bir adreste, satır satır sunar; güvenlik duvarınız onları çeker. openlog güvenlik duvarına erişmez. pfBlockerNG, OPNsense, nftables script\'leri ve benzerleriyle çalışır.';

  @override
  String get firewallsAboutPfsense =>
      'openlog, REST API paketi (sürüm 2) üzerinden tek bir alias\'ın adreslerini değiştirir. Önce pfSense\'te alias\'ı ve onu kullanan engelleme kuralını oluşturun.';

  @override
  String get firewallsAboutCloudflare =>
      'Cloudflare arkasındaki siteler için: kendi güvenlik duvarınız orada ziyaretçinin gerçek adresini görmez. openlog hesabınızdaki tek bir IP listesini değiştirir. Önce listeyi ve onu kullanan kuralı oluşturun.';

  @override
  String get firewallsGuide =>
      'Kendinizi dışarıda bırakmamak için önce rehberi okuyun.';

  @override
  String get firewallsName => 'Ad';

  @override
  String get firewallsUrl => 'pfSense adresi';

  @override
  String get firewallsAlias => 'Alias';

  @override
  String get firewallsAliasHint =>
      'Türü Host(s) olmalı. Elle girilen kayıtlar kalır.';

  @override
  String get firewallsCa => 'CA sertifikası (isteğe bağlı)';

  @override
  String get firewallsCaHint =>
      'PEM. Güvenlik duvarının sertifikası kendi üretimiyse gerekir.';

  @override
  String get firewallsKey => 'API anahtarı';

  @override
  String get firewallsToken => 'API token\'ı';

  @override
  String get firewallsKeyHintPfsense =>
      'Yalnız alias okuyup değiştirebilen ve uygulayabilen bir kullanıcının anahtarı.';

  @override
  String get firewallsKeyHintCloudflare =>
      'Yetki: Account Filter Lists, Edit. Başka bir şey değil.';

  @override
  String get firewallsKeyStored => 'Kayıtlı. Korumak için boş bırakın.';

  @override
  String get firewallsKeyUnreadable =>
      'Kayıtlı anahtar artık okunamıyor (OPENLOG_SECRETS_KEY değişmiş). Yeniden girin.';

  @override
  String get firewallsAccount => 'Hesap kimliği (Account ID)';

  @override
  String get firewallsList => 'Liste';

  @override
  String get firewallsListHint =>
      'Bir IP listesi. Elle girilen kayıtlar kalır.';

  @override
  String get firewallsFetchMinutes => 'Çekilme aralığı (dakika)';

  @override
  String get firewallsFetchMinutesHint =>
      'Güvenlik duvarında ayarladığınız değer. Daha uzun sürerse openlog uyarır.';

  @override
  String get firewallsEnabled => 'Açık';

  @override
  String get firewallsEnabledHint =>
      'Kapatınca engellediği adresler oradan çıkarılır.';

  @override
  String get firewallsSave => 'Kaydet';

  @override
  String get firewallsEdit => 'Düzenle';

  @override
  String get firewallsOff => 'Kapalı';

  @override
  String get firewallsFailing => 'Güncellenemiyor';

  @override
  String firewallsLastFetch(String address) {
    return 'Son çeken $address:';
  }

  @override
  String get firewallsNeverFetched => 'Henüz hiç çekilmedi.';

  @override
  String get firewallsNextFetch => 'Engel sonraki çekişte başlar ve biter.';

  @override
  String get firewallsNoAddress =>
      'Listenin adresi yok, hiçbir güvenlik duvarı onu çekemez.';

  @override
  String get firewallsLastOk => 'Son güncel olduğu an:';

  @override
  String firewallsCounts(String active, String removing) {
    return '$active engelli, $removing kaldırılıyor';
  }

  @override
  String get firewallsNewAddress => 'Yeni adres';

  @override
  String get firewallsConfirmNewAddress => 'Değiştir: eskisi çalışmaz olur';

  @override
  String get firewallsRevoke => 'Adresi iptal et';

  @override
  String get firewallsConfirmRevoke =>
      'İptal et: güvenlik duvarı son listesini tutabilir';

  @override
  String get firewallsCheck => 'Bağlantıyı dene';

  @override
  String get firewallsCheckOk =>
      'Güvenlik duvarı cevap veriyor ve liste yerinde.';

  @override
  String get firewallsRemove => 'Kaldır';

  @override
  String get firewallsConfirmRemoveInUse =>
      'Kaldır ve adresleri orada engelli bırak';

  @override
  String firewallsLeftBehind(String name) {
    return '$name kaldırıldı. Şu adresleri güvenlik duvarından kendiniz çıkarın:';
  }

  @override
  String get firewallsFeedOnce =>
      'Bu adresi güvenlik duvarınıza verin. Yalnız şimdi gösterilir ve ona sahip olan listeyi okuyabilir.';

  @override
  String get firewallsFeedOptions =>
      'Tek tür adres için ?family=4 ya da ?family=6, güvenlik duvarınız boş dosyayı yok sayıyorsa ?empty=placeholder ekleyin.';

  @override
  String get firewallsProtected => 'Korunan adresler';

  @override
  String get firewallsProtectedHint =>
      'Kim isterse istesin engellenmez: ofisleriniz, VPN\'iniz, izleme sistemleriniz ve iş ortaklarınız. Sunucularınızın, alan adlarınızın, openlog\'un, güvenlik duvarlarının ve büyük proxy\'lerin adresleri zaten korunur.';

  @override
  String get firewallsProtectedLabel =>
      'Adresler ve aralıklar, her satıra bir tane';

  @override
  String get telegramTitle => 'Telegram düğmeleri';

  @override
  String get telegramHint =>
      'Telegram hesabını bağlayan kişiler bulguları sohbetten üstlenebilir, /status ve /findings ile sorabilir. openlog oradan hiçbir host\'ta işlem yapmaz.';

  @override
  String get telegramNoChannels =>
      'Düğmeleri açık bir Telegram kanalı yok. Önce kanalda açın.';

  @override
  String get telegramListening => 'Bot okunuyor';

  @override
  String get telegramNotListening => 'Bot okunmuyor';

  @override
  String get telegramYou => 'Siz';

  @override
  String get telegramNotAllowed => 'Bulguları değiştiremez';

  @override
  String get telegramUnlink => 'Bağlantıyı kaldır';

  @override
  String get telegramConfirmUnlink => 'Bu hesabın bağlantısını kaldır';

  @override
  String get telegramChannel => 'Kanal';

  @override
  String get telegramLink => 'Telegram hesabımı bağla';

  @override
  String get telegramLinkAgain => 'Başka bir hesabımı bağla';

  @override
  String telegramSend(String bot) {
    return 'Bunu $bot adresine özel sohbette ya da kanalın sohbetinde gönderin:';
  }

  @override
  String get telegramTheBot => 'bot';

  @override
  String get telegramUntil => 'Bir kez kullanılır, son geçerlilik:';

  @override
  String get telegramLinked => 'Telegram hesabınız bağlandı.';

  @override
  String telegramIgnored(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other:
          '$count mesaj ya da düğme basışı yok sayıldı: başka sohbet ya da hesabı bağlı olmayan biri.',
    );
    return '$_temp0';
  }

  @override
  String get addressSettingsSave => 'Kaydet';

  @override
  String get addressSettingsTitle => 'Bulgulardaki adresler';

  @override
  String get addressSettingsHint =>
      'openlog, genel bir adresin kime ait olduğunu söyler. Dışarıya yalnızca adres gider; özel adresler ve host\'larınızla ilgili bilgiler hiç gönderilmez.';

  @override
  String get addressSettingsLookups =>
      'Genel adresleri DNS\'e sor: adı, ağı ve ülkesi';

  @override
  String get addressSettingsNotAllowed =>
      'Sorgular bu sunucuda kapalı (OPENLOG_SECURITY_ADDRESS_LOOKUPS).';

  @override
  String get addressSettingsKey => 'AbuseIPDB anahtarı (isteğe bağlı)';

  @override
  String get addressSettingsKeyHint =>
      'Anahtar varsa openlog, adresle ilgili bildirimleri AbuseIPDB\'ye de sorar; günde en çok 800 kez.';

  @override
  String get addressSettingsKeyStored =>
      'Kayıtlı. Değiştirmek için yenisini girin';

  @override
  String get addressSettingsKeyRemove => 'Kayıtlı anahtarı sil';

  @override
  String addressSettingsKeySetBy(String email) {
    return 'Ekleyen: $email';
  }

  @override
  String get addressSettingsKeyUnreadable =>
      'Kayıtlı anahtar okunamıyor, çünkü OPENLOG_SECRETS_KEY değişmiş. Yeniden girin.';

  @override
  String get addressSettingsNoSecretsKey =>
      'Anahtar yalnızca şifreli saklanabilir. Önce sunucuda OPENLOG_SECRETS_KEY tanımlayın.';

  @override
  String get addressSettingsLists => 'Kötü adres listeleri';

  @override
  String get addressSettingsListsHint =>
      'Sunucu bu listeleri indirir ve karşılaştırmayı kendisi yapar. Listedeki bir adresten giriş ya da listedeki bir adrese bağlantı bulgu açar.';

  @override
  String get addressSettingsListOff => 'Kapalı';

  @override
  String get addressSettingsNotSynced => 'henüz indirilmedi';

  @override
  String addressSettingsListError(String error) {
    return 'Son indirme başarısız, kayıtlı liste kullanılıyor: $error';
  }

  @override
  String addressSettingsUsedToday(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'bugün $count sorgu',
    );
    return '$_temp0';
  }

  @override
  String addressSettingsEntries(int count, String n) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$n kayıt',
    );
    return '$_temp0';
  }

  @override
  String get reviewSettingsTitle => 'AI ile inceleme';

  @override
  String get reviewSettingsDescription =>
      'Claude gibi bir AI, bir bulguya bakıp saldırı olup olmadığını, nedenini ve ne yapılacağını söyleyebilir. Kapalıyken hiçbir şey gönderilmez.';

  @override
  String get reviewSettingsEnabled => 'AI ile incelemeye izin ver';

  @override
  String get reviewSettingsAutomatic =>
      'Kritik ve yüksek olayları kendiliğinden incele';

  @override
  String get reviewSettingsAutomaticHint =>
      'Karar, bulgunun gittiği kanallara bulgunun ardından tek mesaj olarak gider. PagerDuty ve Opsgenie\'ye gitmez.';

  @override
  String get reviewSettingsQuestions => 'Telegram\'dan gelen soruları cevapla';

  @override
  String get reviewSettingsQuestionsHint =>
      'Telegram hesabını bağlamış kişiler, düğmeleri açık bir kanalın sohbetinde sorabilir: /sor web-1\'e dün gece kim girdi? Aynı anda tek soru. Sorular aşağıdaki sınıra dahildir.';

  @override
  String get reviewSettingsKey => 'Anthropic API anahtarı';

  @override
  String get reviewSettingsKeyHint =>
      'Claude Console\'dan alınan sıradan bir API anahtarı. Şifreli saklanır ve bir daha gösterilmez.';

  @override
  String get reviewSettingsKeyStored =>
      'Kayıtlı. Değiştirmek için yenisini gir';

  @override
  String reviewSettingsKeySetBy(String email) {
    return 'Giren: $email,';
  }

  @override
  String get reviewSettingsKeyRemove => 'Anahtarı sil ve incelemeyi kapat';

  @override
  String get reviewSettingsKeyUnreadable =>
      'Kayıtlı anahtar okunamıyor, çünkü OPENLOG_SECRETS_KEY değişmiş. Yeniden gir.';

  @override
  String get reviewSettingsNoSecretsKey =>
      'Anahtar yalnızca şifreli saklanabilir. Önce sunucuda OPENLOG_SECRETS_KEY\'i ayarla.';

  @override
  String get reviewSettingsModel => 'Model';

  @override
  String get reviewSettingsModelHint =>
      'Claude Opus 5.6 istekleri Anthropic\'te 30 gün saklar. Veri saklamayan (zero data retention) bir hesap Claude Opus 5.5 kullanır.';

  @override
  String get reviewSettingsLimit => '24 saatte en çok inceleme ve soru';

  @override
  String reviewSettingsLimitHint(int count) {
    return 'Son 24 saatte $count tane kullanıldı. Kendiliğinden yapılanlar en çok dörtte üçünü kullanır. Bir inceleme birkaç yüz bin token okuyabilir.';
  }

  @override
  String get reviewSettingsLanguage => 'Cevapların dili';

  @override
  String get reviewSettingsSave => 'İnceleme ayarlarını kaydet';

  @override
  String get reviewSettingsSaved => 'Kaydedildi.';

  @override
  String get reviewSettingsBlockedNoKey =>
      'Kaydetmek için bir Anthropic hesabının API anahtarını girin ya da yukarıdan kendi makinenizdeki inceleyiciyi seçin.';

  @override
  String get reviewSettingsBlockedNotSetUp =>
      'Kaydetmek için önce yukarıdaki komutu sunucuda çalıştırın. İnceleyiciyi o ekler.';

  @override
  String get reviewSettingsBlockedNotAllowed =>
      'Kaydetmek için bu openlog\'un operatörü inceleyiciye organizasyonunuz için izin vermeli.';

  @override
  String get reviewSettingsBlockedConsent =>
      'Kaydetmek için neyin gönderildiğini okuyup altındaki kutuyu işaretleyin.';

  @override
  String get reviewSettingsTest => 'Bağlantıyı test et';

  @override
  String get reviewSettingsTestHint =>
      'Test, kayıtlı anahtarla kısa bir cümle gönderir. Organizasyonunla ilgili hiçbir şey göndermez.';

  @override
  String reviewSettingsTestOk(String model, String seconds) {
    return 'Çalışıyor: $model $seconds saniyede cevap verdi.';
  }

  @override
  String get reviewConsentTitle => 'Anthropic\'e ne gönderilir';

  @override
  String get reviewConsentWhat =>
      'Her incelemede: bulgu ve kanıtları ile Claude\'un çevresinde sorduğu veriler. Bunlar log satırları, komut satırları, kullanıcı adları, adresler, bağlantılar, host\'taki değişiklikler, bir adresin diğer host\'larda nerede geçtiği, önceki kararlar ve notlarındır.';

  @override
  String get reviewConsentQuestions =>
      'Telegram\'dan gelen sorular açıksa: sorulan soru, ondan önceki cevaplar ve organizasyonun herhangi bir host\'u ya da bulgusu hakkında aynı türden veriler. Cevap sohbete yazılır, sohbetteki herkes okuyabilir.';

  @override
  String get reviewConsentMasking =>
      'Parolalar, token\'lar, anahtarlar, kart numaraları, banka hesapları ve e-posta adresleri önce maskelenir. Sıradan bir kelimeye benzeyen gizli değer tanınamaz.';

  @override
  String get reviewConsentWhere =>
      'Veri api.anthropic.com\'a gider ve ne kadar saklanacağı dahil, Anthropic ile kendi sözleşmene göre işlenir.';

  @override
  String get reviewConsentCost =>
      'Ücretini Anthropic hesabın öder. Aşağıdaki sınır inceleme sayısını sınırlar, tutarını değil.';

  @override
  String get reviewConsentOpinion =>
      'Karar bir görüştür ve yanlış olabilir. Hiçbir bulguyu kapatmaz, kabul etmez, değiştirmez.';

  @override
  String get reviewConsentGateway =>
      'Bu openlog\'un operatörü istekleri kendi belirlediği bir adres üzerinden gönderiyor.';

  @override
  String get reviewConsentAgree =>
      'Bunu anladım ve organizasyonum adına bu veriyi Anthropic\'e göndermeye yetkiliyim.';

  @override
  String get reviewSettingsProvider => 'İncelemeyi kim yapar';

  @override
  String get reviewSettingsProviderApi =>
      'openlog, bir Anthropic API anahtarıyla';

  @override
  String get reviewSettingsProviderApiHint =>
      'Bu openlog\'u başkaları da kullanıyorsa doğru seçim budur. Ücreti organizasyonunun anahtarı öder.';

  @override
  String get reviewSettingsProviderOwn => 'Kendi makinendeki bir inceleyici';

  @override
  String get reviewSettingsProviderOwnHint =>
      'openlog\'un yanında çalışan openlog-reviewer, sunucunun operatörünün oturum açtığı bir aracı başlatır; örneğin Claude Code. openlog\'a anahtar gerekmez. Kendi kullanımın içindir ve aracın sağlayıcısıyla kendi sözleşmene tabidir.';

  @override
  String get ownReviewerNotSetUp =>
      'Bu openlog, inceleyiciyle birlikte gelmeden önce kurulmuş. Kurulum betiğini sunucuda yeniden çalıştır: container\'ı ekler, verilerini ve ayarlarını korur.';

  @override
  String get ownReviewerNotConnected =>
      'İnceleyici bağlı değil, yani container\'ı çalışmıyor. Sunucuda container\'a bak ya da kurulum betiğini yeniden çalıştır:';

  @override
  String get ownReviewerInstallerHint =>
      'openlog /opt/openlog-server içinde değilse --dir seçeneğiyle. Kubernetes\'te chart\'ın values dosyasında reviewer.enabled değerini aç.';

  @override
  String get ownReviewerNotAllowed =>
      'İnceleyici, bu openlog\'un operatörünün hesabıyla çalışır. Birden fazla organizasyon olduğu ya da herkes kaydolabildiği için operatör, operatör konsolunda her organizasyona ayrı izin verir.';

  @override
  String get ownReviewerCommand => 'Sunucuda çalıştırılacak komut';

  @override
  String get ownReviewerNotInstalled => 'kurulu değil';

  @override
  String get ownReviewerSignedIn => 'Oturum açık';

  @override
  String get ownReviewerYes => 'evet';

  @override
  String get ownReviewerNo => 'hayır';

  @override
  String get ownReviewerLastJob => 'Son inceleme';

  @override
  String get ownReviewerNever => 'henüz yok';

  @override
  String get ownReviewerIdle =>
      'Bu seçimi kaydedene kadar hiçbir şey yapmaz. Sonra Claude Code\'u Anthropic\'ten indirir (yaklaşık 300 MB); openlog onu içermez.';

  @override
  String get ownReviewerSignIn =>
      'Sunucudaki bir terminalde Claude Code\'da oturum aç:';

  @override
  String get ownReviewerSignInHint =>
      'Komut, kurulu değilse Claude Code\'u kurar ve onun kendi oturum açma adımını başlatır. Bu, Anthropic ile senin aranda: openlog yazdıklarını hiçbir zaman görmez ve saklamaz, yalnızca oturum açık mı bilir. Sayfa kendiliğinden yenilenir.';

  @override
  String get ownReviewerNoCommand =>
      'İnceleyicinin container\'ında openlog-reviewer sign-in çalıştır.';

  @override
  String get ownReviewerTest => 'İnceleyiciyi test et';

  @override
  String get ownReviewerTesting => 'Test sürüyor…';

  @override
  String get ownReviewerTestHint =>
      'Test, araç üzerinden kısa bir cümle gönderir. Organizasyonunla ilgili hiçbir şey göndermez.';

  @override
  String get reviewOwnConsentTitle => 'Kendi inceleyicine ne gider';

  @override
  String get reviewOwnConsentWhat =>
      'Her incelemede: bulgu ve kanıtları ile aracın çevresinde sorduğu veriler. Bunlar log satırları, komut satırları, kullanıcı adları, adresler, bağlantılar, host\'taki değişiklikler, bir adresin diğer host\'larda nerede geçtiği, önceki kararlar ve notlarındır.';

  @override
  String get reviewOwnConsentQuestions =>
      'Telegram\'dan gelen sorular açıksa: sorulan soru, ondan önceki cevaplar ve organizasyonun herhangi bir host\'u ya da bulgusu hakkında aynı türden veriler. Cevap sohbete yazılır, sohbetteki herkes okuyabilir.';

  @override
  String get reviewOwnConsentMasking =>
      'Parolalar, token\'lar, anahtarlar, kart numaraları, banka hesapları ve e-posta adresleri önce maskelenir. Sıradan bir kelimeye benzeyen gizli değer tanınamaz.';

  @override
  String get reviewOwnConsentWhere =>
      'Veri bu sunucudaki openlog-reviewer\'a, oradan da aracın kullandığı servise gider; Claude Code\'da bu Anthropic\'tir. Orada, araçta oturum açan kişinin sözleşmesine göre işlenir.';

  @override
  String get reviewOwnConsentUse =>
      'Kendi kullanımın içindir ve aracın sağlayıcısının şartlarına uyman gerekir. Bu openlog\'u başkaları da kullanıyorsa API anahtarını seç.';

  @override
  String get reviewOwnConsentOpinion =>
      'Karar bir görüştür ve yanlış olabilir. Hiçbir bulguyu kapatmaz, kabul etmez, değiştirmez.';

  @override
  String get reviewOwnConsentTerms =>
      'Anthropic\'in Claude Code\'da oturum açma ve şartlar sayfası';

  @override
  String get reviewOwnConsentAgree =>
      'Bunu anladım ve organizasyonum adına bu veriyi oraya göndermeye yetkiliyim.';

  @override
  String reviewConsentGiven(String email) {
    return 'Onaylayan: $email,';
  }

  @override
  String get reviewNotesTitle => 'İnceleme notları';

  @override
  String get reviewNotesDescription =>
      'İncelemeye bilinen gerçek olarak verilen bilgiler, örneğin \"03:00\'teki rsync yedek işidir\". Claude not önerebilir ama yalnızca bir insan ekler.';

  @override
  String get reviewNotesEmpty => 'Henüz not yok.';

  @override
  String get reviewNotesAdd => 'Not ekle';

  @override
  String get reviewNotesEdit => 'Düzenle';

  @override
  String get reviewNotesDelete => 'Sil';

  @override
  String get reviewNotesConfirmDelete => 'Notu sil';

  @override
  String get reviewNotesSave => 'Notu kaydet';

  @override
  String get reviewNotesText => 'Bilgi';

  @override
  String get reviewNotesTextHint =>
      'Bir iki cümle. Parola yazma: not Anthropic\'e gönderilir.';

  @override
  String get reviewNotesScope => 'Ne hakkında';

  @override
  String get reviewNotesScopesOrganization => 'Her şey';

  @override
  String get reviewNotesScopesHost => 'Bir host';

  @override
  String get reviewNotesScopesRule => 'Bir kural';

  @override
  String get reviewNotesScopesAddress => 'Bir adres';

  @override
  String get reviewNotesValuesHost => 'Host kimliği';

  @override
  String get reviewNotesValuesRule => 'Kural kimliği';

  @override
  String get reviewNotesValuesAddress => 'Adres ya da ağ';

  @override
  String get reviewNotesSuggested => 'Bir inceleme önerdi';

  @override
  String get scannerInstallStart => 'Tarayıcı kur';

  @override
  String get scannerInstallAnother => 'Bir tarayıcı daha kur';

  @override
  String scannerInstallPending(String email) {
    return '$email tarafından oluşturulan bir kod tarayıcısını bekliyor. Kod bir kez gösterildi; yenisi onun yerine geçer. Son geçerlilik:';
  }

  @override
  String get scannerInstallDrop => 'Kodu iptal et';

  @override
  String get scannerInstallWhere => 'Nerede çalışsın?';

  @override
  String get scannerInstallHere => 'openlog\'un çalıştığı makinede.';

  @override
  String get scannerInstallHereHint =>
      'install-server.sh ile yapılmış kurulumlar için.';

  @override
  String get scannerInstallElsewhere => 'Docker olan başka bir makinede.';

  @override
  String get scannerInstallElsewhereHint =>
      'openlog\'un makinesi host\'larınıza erişemiyorsa ya da yükü ondan uzak tutmak istiyorsanız bunu seçin.';

  @override
  String get scannerInstallOpenvas => 'Ağ servislerini de OpenVAS ile tara.';

  @override
  String get scannerInstallOpenvasHint =>
      'Greenbone\'un motoru tarayıcının yanında çalışır; yaklaşık 5 GB indirilir.';

  @override
  String get scannerInstallMemoryHere =>
      'openlog aynı makinedeyse en az 16 GB bellek ve SSD planlayın. Komut önce belleğe bakar, azsa hiçbir şeyi değiştirmez.';

  @override
  String get scannerInstallMemoryElsewhere =>
      'En az 8 GB bellek planlayın. Komut önce buna bakar, azsa hiçbir şeyi değiştirmez.';

  @override
  String scannerInstallPlainHttp(String url) {
    return '$url HTTPS değil. Tarayıcının anahtarı ve GitHub token\'ı ağdan şifresiz geçer.';
  }

  @override
  String get scannerInstallRun =>
      'Bunu o makinede root olarak çalıştırın. Tarayıcıdan başka bir şeyi değiştirmez ve yeniden çalıştırılabilir.';

  @override
  String get scannerInstallOnce => 'Kod bir kez çalışır. Son geçerlilik:';

  @override
  String get scannerInstallDir =>
      'openlog /opt/openlog-server dizininde değilse --dir ile dizinini ekleyin.';

  @override
  String get scannerInstallWaiting => 'Tarayıcı bekleniyor…';

  @override
  String get scannerInstallGone =>
      'Bu kod artık kullanılamaz: süresi doldu ya da yerine yenisi oluşturuldu.';

  @override
  String get scannerInstallAgain => 'Yeni kod oluştur';

  @override
  String scannerInstallNoCommand(String url) {
    return '$url adresi için komut üretilemiyor. Adımlar operasyon kılavuzunda.';
  }

  @override
  String get scannerInstallMaintain => 'Tarayıcıyı güncelle ya da OpenVAS ekle';

  @override
  String get scannerInstallUpdate =>
      'openlog kendini güncellerken aynı makinedeki tarayıcıyı da günceller. Bu komut bunu elle yapar; başka bir makinede --api-url ile openlog\'un adresini ekleyin:';

  @override
  String get scannerInstallAddOpenvas => 'Bu da ona OpenVAS ekler:';

  @override
  String get scannerOptionsTitle => 'Tarayıcı ne yapsın';

  @override
  String get scannerOptionsDescription =>
      'Organizasyonun bütün tarayıcıları için geçerlidir. Bir tarayıcının ortam değişkenleri bu sayfadan önce gelir.';

  @override
  String get scannerOptionsNoEngine =>
      'Hiçbir tarayıcıda bu motor yok; yukarıdaki komut ekler.';

  @override
  String get scannerOptionsRate => 'Saniyedeki istek (Nuclei, ağlar)';

  @override
  String get scannerOptionsRateHint =>
      '1 ile 500 arası. Azı sunucularınızı daha az yorar, daha uzun sürer.';

  @override
  String get scannerOptionsCt => 'Sertifika logu araması';

  @override
  String get scannerOptionsCtHint => 'Alan adlarınızı öğrenir.';

  @override
  String get scannerOptionsCertificates => 'Alan adlarının sertifikalarına bak';

  @override
  String get scannerOptionsToken => 'GitHub token\'ı';

  @override
  String get scannerOptionsTokenHint =>
      'Fine-grained ve salt okunur olmalı. Şifreli saklanır, yalnızca buradan kurulan tarayıcılara verilir ve bir daha gösterilmez.';

  @override
  String get scannerOptionsTokenStored =>
      'Kayıtlı. Değiştirmek için yenisini girin';

  @override
  String scannerOptionsTokenSetBy(String email) {
    return 'Kaydeden: $email,';
  }

  @override
  String get scannerOptionsTokenRemove => 'Kayıtlı token\'ı kaldır';

  @override
  String get scannerOptionsTokenUnreadable =>
      'OPENLOG_SECRETS_KEY değiştiği için openlog kayıtlı token\'ı okuyamıyor. Yeniden girin.';

  @override
  String scannerOptionsTokenMoved(String url) {
    return 'Kayıtlı token yalnızca $url içindir. Yeni adresin token\'ını girin ya da token\'ı kaldırın.';
  }

  @override
  String get scannerOptionsNoSecretsKey =>
      'Token saklamak için OPENLOG_SECRETS_KEY değerini ayarlayın.';

  @override
  String get scannerOptionsGithubUrl => 'GitHub API';

  @override
  String get scannerOptionsGithubUrlHint =>
      'GitHub Enterprise Server için değiştirin: https://<host>/api/v3';

  @override
  String scannerOptionsEnvironment(String name) {
    return '$name bunu ortam değişkeninden alıyor.';
  }

  @override
  String scannerOptionsEnvironmentValue(String name, String value) {
    return '$name bunu ortam değişkeninden alıyor: $value';
  }

  @override
  String get scannerOptionsSave => 'Kaydet';

  @override
  String get scannerOptionsSaved =>
      'Kaydedildi. Tarayıcılar bir dakika içinde uygular.';

  @override
  String get scannerStatusTitle => 'Zafiyet tarayıcı';

  @override
  String get scannerStatusDescription =>
      'openlog-scanner, openlog\'dan iş isteyen ayrı bir container\'dır. Siz kurana kadar kapalıdır; openlog kendisi hiçbir şey başlatmaz.';

  @override
  String get scannerStatusNone => 'Henüz tarayıcı yok.';

  @override
  String get scannerStatusRevoked => 'Anahtarı iptal edildi';

  @override
  String get scannerStatusRevokedHint =>
      'Artık iş isteyemez. Kaldırın; gerekiyorsa yeni bir kodla yeniden kurun.';

  @override
  String get scannerStatusOwnKey =>
      'Birinin oluşturduğu API anahtarını kullanıyor; bu yüzden aşağıdaki GitHub token\'ı ona verilmez.';

  @override
  String get scannerStatusRemove => 'Kaldır';

  @override
  String get scannerSettingsTitle => 'Taramalar ne zaman çalışır';

  @override
  String get scannerSettingsDescription =>
      'Her seferinde tek hedef, bu zaman penceresinin içinde taranır. Pencerenin ya da süre sınırının bitirdiği tarama yarım sayılır ve hiçbir bulguyu kapatmaz.';

  @override
  String get scannerSettingsEnabled => 'Aşağıdaki hedefleri tara';

  @override
  String get scannerSettingsStart => 'Başlangıç';

  @override
  String get scannerSettingsEnd => 'Bitiş';

  @override
  String get scannerSettingsNextDay => 'Ertesi gün';

  @override
  String get scannerSettingsDays => 'Pencerenin başladığı günler';

  @override
  String get scannerSettingsTimezone => 'Saat dilimi';

  @override
  String get scannerSettingsSaved => 'Kaydedildi.';

  @override
  String get scannerSettingsMaxMinutes => 'En uzun tarama (dakika)';

  @override
  String get scannerSettingsMinQod => 'Tespit kalitesi (%)';

  @override
  String get scannerSettingsMinQodHint =>
      'Bunun altındaki OpenVAS sonuçları gösterilmez. 70, yalnızca sürüm numarasından tahmin edilenleri gizler.';

  @override
  String get scannerSettingsSources => 'Tarayıcının adresleri';

  @override
  String get scannerSettingsSourcesHint =>
      'Sunucuların tarayıcıyı gördüğü adresler, en çok 4. Tarama sırasındaki başarısız girişleri o zaman taramayla birlikte kaydedilir, bulgu olmaz.';

  @override
  String get scannerConsentTitle => 'Tarama hedefe ne yapar';

  @override
  String get scannerConsentCommands =>
      'Testler hedefte komut çalıştırabilir. Bir açığı kanıtlamak için test onu kullanır, örneğin id programını çalıştırır.';

  @override
  String get scannerConsentTraffic =>
      'Testler çoğu saldırıya benzeyen binlerce istek gönderir ve bütün portlara bağlanır.';

  @override
  String get scannerConsentLoad =>
      'Zayıf ya da eski bir servis yavaşlayabilir veya durabilir. Servisi durdurmayı amaçlayan testler ve parola denemeleri kapalıdır.';

  @override
  String get scannerConsentLogs =>
      'Hedefteki loglar ve başka güvenlik araçları taramayı gösterir.';

  @override
  String get scannerConsentAgree =>
      'Bunu anladım ve bu sistemleri taratmaya yetkiliyim.';

  @override
  String scannerConsentGiven(String email) {
    return 'Onaylayan: $email,';
  }

  @override
  String get scannerProofIntro =>
      'Alan adının size ait olduğunu kanıtlayın: değeri iki yerden birinde yayınlayın, sonra kontrol edin.';

  @override
  String get scannerProofDns => 'TXT kaydı:';

  @override
  String get scannerProofWeb => 'Ya da içinde başka bir şey olmayan bir sayfa:';

  @override
  String get scannerProofValue => 'Değer:';

  @override
  String get scannerProofCheck => 'Kanıtı kontrol et';

  @override
  String get scannerTargetsTitle => 'Hedefler';

  @override
  String scannerTargetsDescription(String max) {
    return 'Yalnızca burada listelenenler taranır, en çok $max hedef. Her biri her taramadan önce yeniden kontrol edilir.';
  }

  @override
  String get scannerTargetsEmpty => 'Henüz hedef yok.';

  @override
  String get scannerTargetsAdd => 'Hedef ekle';

  @override
  String get scannerTargetsKind => 'Tür';

  @override
  String get scannerTargetsEvery => 'Sıklık';

  @override
  String scannerTargetsDays(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count gün',
      one: '$count gün',
    );
    return '$_temp0';
  }

  @override
  String get scannerTargetsNext => 'sıradaki';

  @override
  String get scannerTargetsRequested => 'sırada ilk';

  @override
  String get scannerTargetsSixHours => '6 saatte bir';

  @override
  String get scannerTargetsSixHoursDomain =>
      'Alan adının kayıtlarına ve sertifikalarına 6 saatte bir bakılır.';

  @override
  String get scannerTargetsNoEngine =>
      'başlayamaz: bağlı tarayıcıların hiçbiri bunu yapamıyor. Yukarıdaki tarayıcılara bakın; OpenVAS ayrıca kurulur.';

  @override
  String get scannerTargetsOff => 'Kapalı';

  @override
  String get scannerTargetsRun => 'Şimdi tara';

  @override
  String get scannerTargetsEnable => 'Aç';

  @override
  String get scannerTargetsDisable => 'Kapat';

  @override
  String get scannerTargetsRemove => 'Kaldır';

  @override
  String scannerTargetsRemoveTitle(String name) {
    return '$name kaldırılsın mı?';
  }

  @override
  String get scannerTargetsRemoveBody => 'Artık taranmaz. Bulguları kalır.';

  @override
  String get scannerTargetsEdit => 'Düzenle';

  @override
  String get scannerTargetsEditTitle => 'Hedefi değiştir';

  @override
  String get scannerAddHost => 'Sunucu ve adres';

  @override
  String get scannerAddHostHint =>
      'Sunucunun son 24 saatte kendisinin bildirdiği ve başka hiçbir sunucuda olmayan özel adresler.';

  @override
  String get scannerAddNoHosts =>
      'Son 24 saatte hiçbir sunucu yalnız kendisine ait özel bir adres bildirmedi.';

  @override
  String get scannerAddDomain => 'Alan adı';

  @override
  String get scannerAddDomainHint =>
      'Sonraki adımda kanıtlarsınız. Alt alan adları ayrı hedeflerdir. Tarayıcı sertifikalarını crt.sh\'e sorar.';

  @override
  String get scannerAddDomainExample => 'example.com';

  @override
  String get scannerAddImage => 'Image';

  @override
  String get scannerAddImageHint => 'Registry\'sinden, oturum açmadan okunur.';

  @override
  String get scannerAddImageExample => 'ghcr.io/acme/shop:1.4';

  @override
  String get scannerAddGithub => 'Hesap ya da repo';

  @override
  String get scannerAddGithubHint =>
      'Tarayıcıya verilen salt okunur token ile.';

  @override
  String get scannerAddGithubExample => 'acme ya da acme/shop';

  @override
  String get scannerAddNetwork => 'Ağ';

  @override
  String get scannerAddNetworkHint =>
      'Agent\'ı olmayan makineleri arar, açık aramaz. Sunucularınızdan birinin içinde olduğu, en çok /22 büyüklüğünde özel bir ağ.';

  @override
  String get scannerAddNetworkExample => '10.0.4.0/24';

  @override
  String scannerAddNetworkHosts(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count sunucu',
      one: '$count sunucu',
    );
    return '$_temp0';
  }

  @override
  String get scannerAddDays => 'Kaç günde bir';

  @override
  String get scannerAddIssuers => 'Beklenen sertifika otoriteleri';

  @override
  String get scannerAddIssuersHint =>
      'Virgülle ayırın. Diğerlerinin sertifikaları o zaman yüksek önemde bildirilir.';

  @override
  String get scannerAddDkim => 'DKIM selector\'ları';

  @override
  String get scannerAddDkimHint =>
      'Virgülle ayırın. Var olmaları gerekir; yaygın olanlara zaten bakılır.';

  @override
  String get scannerKindsHost => 'Sunucu';

  @override
  String get scannerKindsDomain => 'Alan adı';

  @override
  String get scannerKindsImage => 'Container image\'ı';

  @override
  String get scannerKindsGithub => 'GitHub hesabı';

  @override
  String get scannerKindsNetwork => 'Özel ağ';

  @override
  String get checksIntro =>
      'Kendi veriniz hakkında kendi kurallarınız: bir sunucunun kendi veritabanında çalıştırdığı bir sorgu ya da bir veritabanını kimin kullandığının izlenmesi. openlog hiçbir veritabanını değiştirmez. Bir sorgunun neyi okuyabileceğini sunucunun ayarı ve veritabanı hesabının yetkileri belirler.';

  @override
  String get checksGuide => 'Nasıl kurulur';

  @override
  String get checksNewQuery => 'Yeni sorgu';

  @override
  String get checksNewWatch => 'Yeni veritabanı izlemesi';

  @override
  String get checksEmptyHint =>
      'Bir şablondan başlayın; örneğin işlemlerinin toplamını tutmayan bakiye. Önce bir sunucu veritabanı sunmalı: infra agent\'ın ayarındaki custom_checks.';

  @override
  String get checksSqlOnHost =>
      'Sorgu, sunucudaki bir dosyadadır ve openlog\'a gönderilmez.';

  @override
  String get checksVersions => 'Sürümler';

  @override
  String checksVersion(String n) {
    return 'Sürüm $n';
  }

  @override
  String checksRestoredFrom(String n) {
    return '$n. sürümden geri alındı';
  }

  @override
  String get checksRestore => 'Geri al';

  @override
  String get checksConfirmRestore => 'Bunu en yeni sürüm yap';

  @override
  String get checksKindsRows => 'Olmaması gereken satırlar';

  @override
  String get checksKindsNumber => 'Sınırla karşılaştırılan sayı';

  @override
  String get checksKindsEvents => 'Yeni olaylar';

  @override
  String get checksKindHintsRows =>
      'Sorgunun döndürdüğü her satır bir sorundur. Sorgu yeniden boş dönünce bulgu kapanır.';

  @override
  String get checksKindHintsNumber =>
      'Sorgu tek satır döner, ilk kolonu sınırla karşılaştırılır. Sayı normale dönünce bulgu kapanır.';

  @override
  String checksKindHintsEvents(String since) {
    return 'Her satır olmuş bir şeydir ve bir kez bildirilir. Sorguyu $since ile yeni satırlara daraltın; örneğin created_at > \'$since\' (UTC).';
  }

  @override
  String get checksColumnHintsRows =>
      'Sunucudan yalnız bu kolonlar çıkar, kanıt olarak. Hiç kolon yoksa yalnız satır sayısı çıkar.';

  @override
  String get checksColumnHintsNumber =>
      'İlk kolon sayıdır. Sunucudan yalnız bu kolonlar çıkar.';

  @override
  String get checksColumnHintsEvents =>
      'İlk kolon satırı tanımlar; örneğin id. Sunucudan yalnız bu kolonlar çıkar.';

  @override
  String get checksMasksNone => 'Göster';

  @override
  String get checksMasksPartial => 'Son dört karakter';

  @override
  String get checksMasksHash => 'Hash';

  @override
  String get checksTestRun => 'Şimdi dene';

  @override
  String get checksTestRunning => 'Sunucu çalıştırıyor…';

  @override
  String get checksTestTitle => 'Denemenin sonucu';

  @override
  String get checksTestHint =>
      'Bulgu açılmaz. Kimin hangi sorguyu denediği denetim kaydındadır.';

  @override
  String get checksTestExpired =>
      'Sunucu cevap vermedi. Infra agent çalışıyor mu?';

  @override
  String get checksFormName => 'Ad';

  @override
  String get checksFormNameHint => 'Bulguların başlığı olur.';

  @override
  String get checksFormId => 'Kimlik';

  @override
  String get checksFormIdHint => 'Sonra değiştirilemez.';

  @override
  String get checksFormTemplate => 'Şablondan başla';

  @override
  String get checksFormTemplateHint =>
      'Tablolar uydurma bir mağazanındır. Kendi tablolarınızı yazın.';

  @override
  String get checksFormNoTemplate => 'Şablon yok';

  @override
  String get checksFormDatabase => 'Veritabanı';

  @override
  String get checksFormDatabaseHint =>
      'Sunucuların kendi ayarlarında sunduğu veritabanları.';

  @override
  String get checksFormNoHosts =>
      'Henüz hiçbir sunucu veritabanı sunmuyor. Bir infra agent\'ın ayarına custom_checks ekleyin ve sunucuyu openlog\'da onaylayın.';

  @override
  String checksFormNotAllowed(String name) {
    return '$name (sunucu openlog\'dan gelen sorgulara izin vermiyor)';
  }

  @override
  String get checksFormKind => 'Tür';

  @override
  String get checksFormSql => 'Sorgu';

  @override
  String get checksFormSqlHint =>
      'Tek bir SELECT. Salt okunur transaction\'da, süre sınırıyla, sunucunun seçtiği hesapla çalışır.';

  @override
  String get checksFormColumns => 'Kolonlar';

  @override
  String checksFormColumnName(String n) {
    return '$n. kolon';
  }

  @override
  String checksFormRemoveColumn(String n) {
    return '$n. kolonu kaldır';
  }

  @override
  String get checksFormAddColumn => 'Kolon ekle';

  @override
  String get checksFormAllowedRows => 'Kabul edilen satır';

  @override
  String get checksFormAllowedRowsHint => 'Bilinen ve sorun olmayan satırlar.';

  @override
  String get checksFormOperator => 'Karşılaştırma';

  @override
  String get checksFormThreshold => 'Sayı şöyleyse bildir';

  @override
  String get checksFormInterval => 'Kaç dakikada bir';

  @override
  String get checksFormTimeout => 'Süre sınırı (saniye)';

  @override
  String get checksFormRemediationHint => 'Bulguyla birlikte gösterilir.';

  @override
  String get checksFormCreate => 'Oluştur';

  @override
  String get checksFormSave => 'Kaydet';

  @override
  String get checksWatchIntro =>
      'Veritabanının denetim logunu okur; logun openlog\'a ulaşması gerekir. Hassas tablolara başkasının yazması, şema ya da yetki değişikliği, beklenmeyen istemci ve yeme her dokunuş anında bildirilir. Kopyalanacak ayarlar rehberde.';

  @override
  String get checksWatchHost => 'Sunucu';

  @override
  String get checksWatchEngine => 'Veritabanı';

  @override
  String get checksWatchDatabase => 'Veritabanının adı';

  @override
  String get checksWatchDatabaseHint => 'Logunun yazdığı gibi.';

  @override
  String get checksWatchContainer => 'Container';

  @override
  String get checksWatchContainerHint =>
      'Yalnız veritabanı bir container\'ın çıktısına log yazıyorsa.';

  @override
  String get checksWatchInspect => 'Denetim ayarlarına bak';

  @override
  String get checksWatchInspectHint =>
      'Agent, custom_checks\'in bu kaydıyla beş dakikada bir denetimin hâlâ açık olduğuna bakar.';

  @override
  String get checksWatchNoInspect => 'Hayır';

  @override
  String get checksWatchQuiet => 'Sessizliği bildir (dakika)';

  @override
  String get checksWatchQuietHint => '0 = hiçbir zaman.';

  @override
  String get checksWatchTables => 'Hassas tablolar';

  @override
  String get checksWatchTablesHint =>
      'Her satıra bir tane, şemasıyla ya da şemasız.';

  @override
  String get checksWatchWriters => 'Kim yazabilir';

  @override
  String get checksWatchWritersHint =>
      'rol@istemci, her satıra bir tane. Şemayı da değiştirebilirler. İstemci bir adres, bir ağ, local ya da * olur.';

  @override
  String get checksWatchClients => 'Kim yalnız bağlanabilir';

  @override
  String get checksWatchClientsHint =>
      'rol@istemci; örneğin yedekler ve kontrollerin hesabı.';

  @override
  String get checksWatchDecoyRoles => 'Yem hesaplar';

  @override
  String get checksWatchDecoyRolesHint =>
      'Yalnız yem olarak duran, hiçbir yetkisi olmayan hesaplar.';

  @override
  String get checksWatchDecoyTables => 'Yem tablolar';

  @override
  String get checksWatchDecoyTablesHint =>
      'Her satıra bir tablo, ardından onu okuması beklenenler.';

  @override
  String get operatorActionsAllowScanner => 'Taramaya izin ver';

  @override
  String get operatorActionsAllowScannerHint =>
      'Organizasyonun yöneticileri bir tarayıcı kurup neyi tarayacağını seçebilir. Yalnızca güvendiğiniz organizasyonlara izin verin; kendi ağınızda sadece kendi organizasyonunuz için tarayıcı çalıştırın.';

  @override
  String get operatorActionsDenyScanner => 'Tarama iznini kaldır';

  @override
  String get operatorActionsAllowReviewer => 'İnceleyiciye izin ver';

  @override
  String get operatorActionsAllowReviewerHint =>
      'Organizasyon, bulgularını bu kurulumun openlog-reviewer\'ına inceletebilir; o da sunucuda sizin oturum açtığınız hesapla çalışır. Yalnızca kendi organizasyonlarınıza izin verin: başkaları için doğru seçim kendi API anahtarlarıdır.';

  @override
  String get operatorActionsDenyReviewer => 'İnceleyici iznini kaldır';

  @override
  String get stepUpTitle => 'Siz olduğunuzu doğrulayın';

  @override
  String get stepUpBody =>
      'Bu değişiklik parolanızı yeniden ister. Ardından 10 dakika boyunca, yalnızca bu cihazda ve bu organizasyonda çalışır.';

  @override
  String get stepUpOnceTitle => 'Bu değişikliği doğrulayın';

  @override
  String get stepUpOnceBody =>
      'Kalıcı bir değişiklik olduğu için parolanız her seferinde sorulur, hassas değişiklikler açıkken de. Sunucu e-posta gönderiyorsa size bir e-posta gelir.';

  @override
  String get stepUpCodeHint =>
      'Kimlik doğrulama uygulamanızdaki kod ya da bir kurtarma kodu. Bir kod bir kez çalışır.';

  @override
  String get stepUpConfirm => 'Doğrula';

  @override
  String get stepUpWrongPassword => 'Parola yanlış.';

  @override
  String get stepUpNeedsCode =>
      'Hesabınızda iki adımlı giriş açık. Bir kod da girin.';

  @override
  String get stepUpTooMany =>
      'Çok fazla yanlış deneme. Biraz bekleyin ya da web konsolunu kullanın.';

  @override
  String get stepUpCancelled => 'Doğrulanmadı; hiçbir şey değişmedi.';

  @override
  String get stepUpOlderServer =>
      'Bu sunucu bu değişiklikleri uygulamadan henüz kabul etmiyor. openlog\'u güncelleyin ya da web konsolunu kullanın.';

  @override
  String get stepUpNoPassword =>
      'Tek oturum açma ile girdiğiniz için hesabınızın parolası yok. Uygulama siz olduğunuzu doğrulayamaz; bu değişiklikleri web konsolunda yapın.';

  @override
  String stepUpActive(String time) {
    return 'Hassas değişiklikler bu cihazda $time saatine kadar açık.';
  }

  @override
  String get stepUpEnd => 'Şimdi kapat';

  @override
  String get copy => 'Kopyala';

  @override
  String get copied => 'Kopyalandı';

  @override
  String get share => 'Paylaş';

  @override
  String get close => 'Kapat';

  @override
  String get setupSaved => 'Kaydedildi.';

  @override
  String get securityRequired => 'Zorunlu.';

  @override
  String get securityTabSettings => 'Ayarlar';

  @override
  String get securitySettingsHint =>
      'Bir kez kurulan şeyler. Çoğu değişiklik parolanızı ister.';

  @override
  String firewallsRemoveTitle(String name) {
    return '$name kaldırılsın mı?';
  }

  @override
  String get firewallsRemoveBody => 'openlog artık orada adres engelleyemez.';

  @override
  String get firewallsUnprotectTitle =>
      'Bunlar artık engellenebilir. Kaydedilsin mi?';

  @override
  String get reviewSettingsKeyRemoveBody =>
      'Artık hiçbir bulgu incelenmez; devam etmek için anahtarı yeniden girmek gerekir.';

  @override
  String get scannerUnavailable =>
      'Bu organizasyon için tarama açık değil. Kurulum başkalarına da açık olduğu için izni operatörü organizasyon başına verir: Operatör, organizasyon, Taramaya izin ver.';

  @override
  String scannerConnected(String name) {
    return '$name bağlandı. Şimdi aşağıda taramayı açın ve hedef ekleyin.';
  }

  @override
  String scannerLoopback(String url) {
    return 'Uygulama $url adresini kullanıyor; başka bir makine buna ulaşamaz. Uygulamayı o makinenin ulaşabildiği adrese bağlayıp kodu orada oluşturun.';
  }

  @override
  String scannerStatusRemoveTitle(String name) {
    return '$name kaldırılsın mı?';
  }

  @override
  String get scannerStatusRemoveBody =>
      'Anahtarı iptal edilir ve çalıştırdığı tarama biter. Yeniden kullanmak için yeni bir kodla kurun.';

  @override
  String get scannerOptionsTokenRemoveBody =>
      'Yeni bir token girilene kadar GitHub taranmaz.';

  @override
  String get addressSettingsKeyRemoveBody =>
      'Yeni bir anahtar girilene kadar AbuseIPDB\'ye sorulmaz.';

  @override
  String get telegramOpen => 'Sohbeti aç';

  @override
  String get checksDeleteTitle => 'Bu kontrol silinsin mi?';

  @override
  String get checksDeleteBody =>
      'Sürümleri ve sonuçları silinir. Bulguları kalır.';

  @override
  String get checksSwitchOn => 'Aç';

  @override
  String get checksColumnLeaves => 'Sunucudan çıkışı';

  @override
  String get dmarcUpload => 'Rapor yükle';

  @override
  String get dmarcFileTooLarge => 'Dosya 16 MB\'den büyük.';

  @override
  String get scannerPermissionTitle =>
      'Tarayıcıyı ve inceleyiciyi kimler kullanabilir';

  @override
  String get scannerPermissionHint =>
      'İşletmeci için: bu kurulumdaki hangi organizasyonlar tarayıcıyı ve inceleyiciyi kullanabilir.';

  @override
  String get scannerPermissionSearch => 'Organizasyon ara';

  @override
  String get scannerPermissionEmpty => 'Eşleşen organizasyon yok.';

  @override
  String get scannerPermissionAllowed => 'Tarama izni var';

  @override
  String get scannerPermissionReviewerAllowed => 'İnceleyici izni var';

  @override
  String get operatorActionsDone => 'Tamamlandı.';

  @override
  String get operatorActionsExtendTrial => 'Denemeyi uzat';

  @override
  String get operatorActionsForceLogout => 'Üyelerin oturumlarını kapat';

  @override
  String get operatorActionsNoTrialPlans =>
      'Katalogda trial_days tanımlayan plan yok.';

  @override
  String get operatorActionsResendVerification =>
      'Sahiplere doğrulama e-postası gönder';

  @override
  String get operatorActionsResetNotifications => 'Kota bildirimlerini sıfırla';

  @override
  String get operatorActionsSupport => 'Destek görünümünü aç';

  @override
  String get operatorActionsSupportUnavailable =>
      'Organizasyon destek erişimine izin vermedi.';

  @override
  String get operatorActionsSuspend => 'Askıya al';

  @override
  String get operatorActionsTitle => 'Eylemler';

  @override
  String get operatorActionsTrial => 'Deneme başlat';

  @override
  String get operatorActionsTrialDays => 'Gün';

  @override
  String get operatorActionsTrialDaysDefault => 'plan varsayılanı';

  @override
  String get operatorActionsTrialPlan => 'Deneme planı';

  @override
  String operatorActionsTrialPlanOption(int count, String name) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$name ($count gün)',
      one: '$name ($count gün)',
    );
    return '$_temp0';
  }

  @override
  String get operatorActionsUnsuspend => 'Askıyı kaldır';

  @override
  String get operatorColumnsHosts => 'Sunucular';

  @override
  String get operatorColumnsIngest => 'Veri alımı (dönem)';

  @override
  String get operatorColumnsLastIngest => 'Son veri alımı';

  @override
  String get operatorColumnsMembers => 'Üyeler';

  @override
  String get operatorDetailAudit => 'Son denetim kayıtları';

  @override
  String get operatorDetailCreated => 'Oluşturulma';

  @override
  String get operatorDetailDisabled => 'devre dışı';

  @override
  String get operatorDetailDomains => 'Doğrulanmış alan adları';

  @override
  String get operatorDetailFlags => 'İşaretler';

  @override
  String get operatorDetailInvitations => 'Bekleyen davetler';

  @override
  String get operatorDetailKeys => 'Kimlik bilgileri';

  @override
  String operatorDetailKeysValue(int license, int revoked, int api, int scim) {
    return '$license lisans anahtarı ($revoked iptal) · $api API anahtarı · $scim SCIM token\'ı';
  }

  @override
  String get operatorDetailLastIngest => 'Son veri alımı';

  @override
  String get operatorDetailMembers => 'Üyeler';

  @override
  String get operatorDetailNoQuota => 'Henüz değerlendirilmedi.';

  @override
  String get operatorDetailNoSso => 'SSO bağlantısı yok.';

  @override
  String get operatorDetailNoSupportSessions => 'Destek oturumu yok.';

  @override
  String get operatorDetailOverview => 'Genel bakış';

  @override
  String get operatorDetailPlan => 'Plan';

  @override
  String get operatorDetailQuota => 'Kota durumu';

  @override
  String get operatorDetailSso => 'Tek oturum açma';

  @override
  String get operatorDetailSsoEnabled => 'etkin';

  @override
  String get operatorDetailSsoEnforced => 'zorunlu';

  @override
  String get operatorDetailSsoJit => 'JIT';

  @override
  String get operatorDetailSupportAccess => 'Destek erişimi bitişi';

  @override
  String get operatorDetailSupportSessions => 'Destek oturumları';

  @override
  String get operatorDetailTenant => 'Tenant';

  @override
  String get operatorDetailTrialEnds => 'Deneme bitişi';

  @override
  String get operatorDetailUnverified => 'doğrulanmamış';

  @override
  String get operatorDetailUsage => 'Bu dönemki veri alımı';

  @override
  String get operatorDetailUsageUnavailable =>
      'Kullanım verisi şu anda alınamıyor.';

  @override
  String get operatorEmpty => 'Eşleşen organizasyon yok.';

  @override
  String get operatorFiltersAny => 'Tümü';

  @override
  String get operatorFiltersPlan => 'Plan';

  @override
  String get operatorFiltersSearchPlaceholder =>
      'Ad, tenant, id veya üye e-postası';

  @override
  String get operatorFiltersState => 'Durum';

  @override
  String get operatorFlagsActioned => 'İşlem yapıldı';

  @override
  String get operatorFlagsAutoSuspended => 'Otomatik askıya alındı';

  @override
  String get operatorFlagsDismiss => 'Yok say';

  @override
  String get operatorFlagsEmpty => 'Açık işaret yok.';

  @override
  String get operatorFlagsKindsIngestSourceIps => 'Çok sayıda kaynak adres';

  @override
  String get operatorFlagsKindsIngestSpike => 'Veri alımı sıçraması';

  @override
  String get operatorFlagsKindsNewOrgHosts => 'Yeni organizasyonda çok sunucu';

  @override
  String get operatorFlagsLastSeen => 'Son görülme';

  @override
  String get operatorFlagsNote => 'Not';

  @override
  String operatorFlagsOccurrences(int count) {
    return '$count kez görüldü';
  }

  @override
  String get operatorFlagsStatusActioned => 'işlem yapıldı';

  @override
  String get operatorFlagsStatusDismissed => 'reddedildi';

  @override
  String get operatorFlagsStatusOpen => 'açık';

  @override
  String get operatorForceLogoutHint =>
      'Tüm üyelerin tarayıcı ve telefon oturumları kapanır.';

  @override
  String get operatorSaasModeOff =>
      'OPENLOG_SAAS_MODE kapalı: askıya alma, sınırlar, deneme süreleri ve kötüye kullanım tespiti uygulanmıyor.';

  @override
  String get operatorSortCreated => 'En yeni';

  @override
  String get operatorSortIngest => 'Dönem veri alımı';

  @override
  String get operatorSortLastIngest => 'Son veri alımı';

  @override
  String get operatorSortMembers => 'Üyeler';

  @override
  String get operatorSortName => 'Ad';

  @override
  String get operatorStatesActive => 'Etkin';

  @override
  String get operatorStatesFlagged => 'İşaretli';

  @override
  String get operatorStatesSuspended => 'Askıda';

  @override
  String get operatorStatesTrial => 'Deneme';

  @override
  String get operatorSupportHint =>
      'Organizasyonu salt okunur görürsünüz. Açtığınız her sayfa onun denetim kaydına yazılır.';

  @override
  String get operatorSuspendHint =>
      'Organizasyon salt okunur olur ve yeni verisi reddedilir.';

  @override
  String get operatorTabsFlagged => 'İşaretlenenler';

  @override
  String get operatorTabsOrganizations => 'Organizasyonlar';

  @override
  String get operatorTitle => 'Operatör konsolu';

  @override
  String operatorTotal(int count) {
    return '$count organizasyon';
  }

  @override
  String saasSupportBanner(String org, String date) {
    return '$org için destek görünümü (salt okunur). Açtığınız her sayfa organizasyonun denetim kaydına yazılır. Bitiş: $date.';
  }

  @override
  String get saasSupportEnded => 'Destek görünümü sona erdi.';

  @override
  String get saasSupportExit => 'Destek görünümünden çık';

  @override
  String get scannerPermissionReasonHint =>
      'En az 3 karakter. Organizasyon bunu denetim kaydında görür.';

  @override
  String get telegramSharedBot =>
      'Bu botu başka bir program da okuyor. Telegram mesajları yalnızca birine verir; komutlar ve düğme basışları bu yüzden kaybolur. openlog\'a kendi botunu verin ya da diğer programı durdurun.';

  @override
  String get telegramOwnBotCreate =>
      'Telegram\'da @BotFather\'a /newbot yazıp yeni bir bot açın ve verdiği token\'ı kopyalayın.';

  @override
  String get telegramOwnBotAdd =>
      'Yeni botu bildirimlerin gittiği gruba ekleyin. Özel sohbet kullanıyorsanız bota /start yazın.';

  @override
  String get telegramOwnBotToken =>
      'Kanalı düzenleyip token\'ı yeni botunkiyle değiştirin, sonra burada hesabınızı bağlayın.';

  @override
  String get expectedImport => 'Girişleri içe aktar';

  @override
  String get expectedImportTooLarge => 'Dosya 256 KB\'den büyük.';

  @override
  String get expectedImportLines => 'Kullanıcı, ağ ve host satırları';

  @override
  String get expectedImportLinesHint =>
      'Virgül, noktalı virgül, sekme ya da boşlukla ayrılır. * hepsi demektir. Host, adıyla ya da id\'siyle yazılır. # yorum başlatır.';

  @override
  String get expectedImportFile => 'Ya da bir dosya seçin';

  @override
  String get expectedImportCheck => 'Satırları denetle';

  @override
  String get expectedImportSave => 'Kaydet';

  @override
  String expectedImportLine(String line) {
    return 'Satır $line';
  }

  @override
  String get expectedImportEmpty => 'İçe aktarılacak satır yok.';

  @override
  String expectedImportErrors(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count satır kullanılamıyor. Hiçbir şey kaydedilmedi.',
    );
    return '$_temp0';
  }

  @override
  String expectedImportPreview(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count kayıt kaydedilecek:',
    );
    return '$_temp0';
  }

  @override
  String get notifyTitle => 'Hemen gönderilenler';

  @override
  String get notifyHint =>
      'Bir olayın bir dakika içinde gönderilmesi için ne kadar önemli olması gerektiği. Daha hafif olanlar günlük özeti bekler. Taramanın bulduğu bir ayar gibi durumlar, yeni tehlikeli hale gelmedikçe özeti bekler.';

  @override
  String get notifyFrom => 'Hemen gönder';

  @override
  String get notifyCritical => 'Yalnızca kritik';

  @override
  String get notifyHigh => 'Kritik ve yüksek';

  @override
  String get notifyMedium => 'Kritik, yüksek ve orta';

  @override
  String get notifyLow => 'Bilgi dışında hepsi';

  @override
  String get profilerTitle => 'Tüm makine profilleyicisi';

  @override
  String get profilerVersionUnknown => 'Sürüm bildirilmedi';

  @override
  String get profilerRunning => 'Çalışıyor';

  @override
  String get profilerNotRunning => 'Çalışmıyor';

  @override
  String profilerBehind(String version) {
    return 'Infra agent\'tan eski ($version)';
  }

  @override
  String get profilerSoon => 'Infra agent onu birkaç dakika içinde günceller.';

  @override
  String profilerRolledBack(String version) {
    return '$version bu sunucuda çalışmadı, önceki sürüme dönüldü. Bir sonraki sürüm yeniden denenir.';
  }

  @override
  String profilerFailed(String version) {
    return '$version sürümüne güncelleme olmadı.';
  }

  @override
  String securityReportHeading(String organization) {
    return 'Güvenlik raporu: $organization';
  }

  @override
  String get securityReportLimits =>
      'Bu rapor openlog\'un ne gördüğünü ve openlog\'da neye karar verildiğini söyler. Denetim ya da sertifika yerine geçmez. Neleri kapsamadığı en sonda yazar.';

  @override
  String get securityReportPeriod => 'Dönem';

  @override
  String get securityReportPeriodsD30 => 'son 30 gün';

  @override
  String get securityReportPeriodsD90 => 'son 90 gün';

  @override
  String get securityReportPeriodsD365 => 'son 1 yıl';

  @override
  String get securityReportCreatedAt => 'Oluşturulma';

  @override
  String get securityReportCreatedBy => 'Oluşturan';

  @override
  String securityReportByKey(String name) {
    return 'API anahtarı $name';
  }

  @override
  String get securityReportTilesOpen => 'Açık bulgu';

  @override
  String get securityReportTilesOverdue => 'Gecikmiş';

  @override
  String get securityReportTilesAttacks => 'Dönemdeki saldırılar';

  @override
  String get securityReportTilesMedian => 'Medyan düzeltme süresi';

  @override
  String get securityReportTilesOnTime => 'Zamanında düzeltilen';

  @override
  String get securityReportTilesAccepted => 'Kabul edilen risk';

  @override
  String get securityReportOpen => 'Açık bulgular';

  @override
  String get securityReportOpenHint =>
      'Şu an açık ve üstlenilmiş olanlar, en önemlisi başta.';

  @override
  String get securityReportNoneOpen => 'Açık bulgu yok.';

  @override
  String get securityReportOpenSince => 'açılma';

  @override
  String get securityReportOverdue => 'Gecikenler';

  @override
  String get securityReportOverdueHint =>
      'Düzeltme hedefi geçmiş açık bulgular, en çok geciken başta.';

  @override
  String get securityReportNoneOverdue => 'Geciken bulgu yok.';

  @override
  String get securityReportFix => 'Bulgular ne kadar hızlı düzeltiliyor';

  @override
  String get securityReportFixHint =>
      'Dönemdeki bulgular, önem derecesine göre. Süre, bulgunun son açılışından başlar.';

  @override
  String get securityReportFixColumnsTarget => 'Hedef';

  @override
  String get securityReportFixColumnsOpened => 'Açılan';

  @override
  String get securityReportFixColumnsClosed => 'Kapanan';

  @override
  String get securityReportFixColumnsFixed => 'Düzeltilen';

  @override
  String get securityReportFixColumnsMedian => 'Medyan düzeltme süresi';

  @override
  String get securityReportFixColumnsOnTime => 'Zamanında düzeltilen';

  @override
  String get securityReportFixColumnsHandled =>
      'Bir kişinin kapattığı (medyan)';

  @override
  String get securityReportFixColumnsOverdue => 'Şu an geciken';

  @override
  String get securityReportAll => 'Tümü';

  @override
  String get securityReportFixNotesFixed =>
      'Düzeltilen: openlog yeniden baktı ve sorun artık yoktu.';

  @override
  String get securityReportFixNotesHandled =>
      'Bir kişinin kapattığı: biri konunun kapandığını söyledi; örneğin incelenen bir olay. openlog bunu denetlemediği için düzeltilmiş sayılmaz.';

  @override
  String get securityReportFixNotesAccepted =>
      'Kabul edilen risk düzeltilmiş sayılmaz. Sonradan düzeltilirse kabul edildiği süre de hesaba girer.';

  @override
  String get securityReportFixNotesReopened =>
      'Geri gelen bulgu düzeltilmiş değil, açık sayılır. Kapananlara, openlog yeniden görmeye başladığı için biten bulgular da dahildir; örneğin susmuş bir sensör.';

  @override
  String get securityReportAttacks => 'Saldırılar';

  @override
  String get securityReportAttacksHint =>
      'Birbirine ait olan ve dönem içinde hareket görülen bulgular, en önemlisi başta.';

  @override
  String get securityReportNoAttacks => 'Bu dönemde saldırı görülmedi.';

  @override
  String get securityReportAccepted => 'Kabul edilen riskler';

  @override
  String get securityReportAcceptedHint =>
      'Şimdilik düzeltilmeyenler: nedeni, kimin sorumlu olduğu ve ne zamana kadar.';

  @override
  String get securityReportNoneAccepted => 'Kabul edilen risk yok.';

  @override
  String get securityReportPatterns => 'Uyan her şey için';

  @override
  String get securityReportEveryHost => 'tüm host\'lar';

  @override
  String securityReportCovers(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count bulguyu kapsıyor',
      one: '$count bulguyu kapsıyor',
    );
    return '$_temp0';
  }

  @override
  String get securityReportUntil => 'bitiş';

  @override
  String get securityReportBlocks => 'Engelli adresler';

  @override
  String get securityReportBlocksHint =>
      'Şu anda firewall\'da engelli olan adresler.';

  @override
  String get securityReportNoBlocks => 'Engelli adres yok.';

  @override
  String get securityReportCoverage => 'Ne izleniyor';

  @override
  String get securityReportCoverageHint =>
      'Bulgu olmaması iki anlama gelebilir: ya bir şey olmadı ya da bakan yok.';

  @override
  String securityReportHostsSeen(int seen, int total) {
    return '$total Linux host\'un $seen tanesi tam görülüyor: sensör, sistem logu, dosyalar, programlar ve bağlantılar.';
  }

  @override
  String securityReportRulesOn(int on, int total) {
    return '$total kuralın $on tanesi şu anda bir şey bulabilir.';
  }

  @override
  String get securityReportAreasTodo => 'İzlenmeyen ya da kısmen izlenenler';

  @override
  String get securityReportAreasOptional => 'Kullanılmayan ek koruma';

  @override
  String get securityReportAreasOn => 'İzlenenler';

  @override
  String get securityReportCompliance => 'Uyum';

  @override
  String get securityReportComplianceHint =>
      'Her çerçevede openlog\'un bir kısmını izlediği madde sayısı. Bu bir haritadır, değerlendirme değil.';

  @override
  String get securityReportControls => 'Madde';

  @override
  String get securityReportWithOpen => 'Açık bulgusu olan';

  @override
  String get securityReportWithoutOpen => 'İzlenen, açık bulgusu olmayan';

  @override
  String get securityReportNotMonitored => 'İzlenmeyen';

  @override
  String get securityReportBackup => 'openlog\'un yedeği';

  @override
  String get securityReportLastBackup => 'Son yedek';

  @override
  String get securityReportLastTest => 'Son geri yükleme testi';

  @override
  String get securityReportBackupProblem => 'Sorun';

  @override
  String get securityReportNoBackup =>
      'Burada bilinmiyor: openlog bu sunucuda yedek almıyor ya da hesabınızın sunucu ayarlarını görme yetkisi yok.';

  @override
  String get securityReportNotCovered => 'Bu raporun kapsamadıkları';

  @override
  String get securityReportNotCoveredItemsWatched =>
      'Yukarıda izlenmediği yazan her şey ve openlog\'un hiç bilmediği sistemler.';

  @override
  String get securityReportNotCoveredItemsAssessment =>
      'Süreçler, sözleşmeler ve eğitimler. openlog bunları göremez; buradaki hiçbir sayı bir gereksinimin karşılandığını söylemez.';

  @override
  String get securityReportNotCoveredItemsNow =>
      'Geçmişteki durum. Açık bulgular, önem dereceleri, düzeltme hedefleri ve kapsam, raporun oluşturulduğu andakilerdir. Çözülen bulgular 400 gün sonra silinir.';

  @override
  String get securityReportNotCoveredItemsDelay =>
      'Düzeltmenin tam anı. openlog bunu bir sonraki bakışında fark eder; bir taramada bu günler sonra olabilir.';

  @override
  String get securityReportNotCoveredItemsGone =>
      'Sorunun çözüldüğü mü, ortadan kalktığı mı. Artık çalışmayan bir image düzeltilmiş sayılır.';

  @override
  String get securityReportNotCoveredItemsBackups =>
      'Kendi sistemlerinizin yedekleri. Yalnız openlog\'un kendi yedeği gösterilir.';

  @override
  String securityReportMore(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count tanesi daha var, burada gösterilmiyor.',
      one: '$count tanesi daha var, burada gösterilmiyor.',
    );
    return '$_temp0';
  }

  @override
  String get securityTabReport => 'Rapor';

  @override
  String get securityReportPrint => 'Web\'de yazdır ya da PDF olarak kaydet';

  @override
  String securityReportMinutes(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count dakika',
      one: '$count dakika',
    );
    return '$_temp0';
  }

  @override
  String securityReportHours(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count saat',
      one: '$count saat',
    );
    return '$_temp0';
  }

  @override
  String get securityReportOneDay => '1 gün';

  @override
  String securityReportDays(String value) {
    return '$value gün';
  }

  @override
  String get securityRuleFormNewTitle => 'Yeni kural';

  @override
  String get ruleFormCopyTitle => 'Yerleşik kuralın kopyası';

  @override
  String get ruleFormCopy => 'Kendi kuralım olarak kopyala';

  @override
  String get ruleFormNotCopied =>
      'Bu kuralın olaylarını yalnızca openlog üretebilir, bu yüzden kopyalanamaz.';

  @override
  String get ruleFormStartTitle => 'Nereden başlamak istersiniz?';

  @override
  String get ruleFormStartLine => 'Logdaki bir satırdan';

  @override
  String get ruleFormStartLineHint =>
      'İlginizi çeken bir satır bulun, gerisini openlog önerir.';

  @override
  String get ruleFormStartEmpty => 'Boş kural';

  @override
  String get ruleFormStartEmptyHint => 'Her şeyi kendiniz tarif edin.';

  @override
  String get ruleFormStartAgain => 'Başka bir şeyden başla';

  @override
  String get ruleFormStartSearch => 'Satırda geçen metin';

  @override
  String get ruleFormStartProgram => 'Program';

  @override
  String get ruleFormStartPeriod => 'Dönem';

  @override
  String ruleFormStartSimilar(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Böyle $count satır',
    );
    return '$_temp0';
  }

  @override
  String get ruleFormStartNone =>
      'Satır bulunamadı. Kurallar sistem logunu okur; uygulama ve container logları burada yoktur.';

  @override
  String get ruleFormHoursH1 => 'Son 1 saat';

  @override
  String get ruleFormHoursH24 => 'Son 24 saat';

  @override
  String get ruleFormHoursH168 => 'Son 7 gün';

  @override
  String get ruleFormInHoursH1 => 'Son 1 saatte';

  @override
  String get ruleFormInHoursH24 => 'Son 24 saatte';

  @override
  String get ruleFormInHoursH168 => 'Son 7 günde';

  @override
  String get ruleFormStep1 => 'Ne fark edilsin';

  @override
  String get ruleFormStep2 => 'Bulgu ne desin';

  @override
  String get ruleFormStep3 => 'Deneyin';

  @override
  String get ruleFormSource => 'Nereye bakılsın';

  @override
  String get ruleFormSourcesSsh => 'SSH girişleri';

  @override
  String get ruleFormSourcesSudo => 'sudo ile çalıştırılan komutlar';

  @override
  String get ruleFormSourcesProgram => 'Bir programın logu';

  @override
  String get ruleFormSourcesAnyProgram => 'Sistem logu, bütün programlar';

  @override
  String get ruleFormSourcesProcessCreation => 'Başlatılan programlar (sensör)';

  @override
  String get ruleFormSourcesNetworkConnection =>
      'Programların bağlantıları (sensör)';

  @override
  String get ruleFormSourcesFileEvent => 'Değişen dosyalar (sensör)';

  @override
  String get ruleFormSourcesDatabaseActivity => 'İzlenen bir veritabanı';

  @override
  String get ruleFormProgramName => 'Programın adı';

  @override
  String get ruleFormProgramHint =>
      'Logda yazdığı gibi, örneğin nginx ya da backup.';

  @override
  String get ruleFormGroupsAll => 'Hepsi doğruysa';

  @override
  String get ruleFormGroupsAny => 'En az biri doğruysa';

  @override
  String get ruleFormGroupsExcept => 'Şunlar hariç';

  @override
  String get ruleFormAddAll => 'Koşul';

  @override
  String get ruleFormAddAny => 'Ya da bu';

  @override
  String get ruleFormAddExcept => 'İstisna';

  @override
  String get ruleFormAddGroupAny => '\"En az biri\" grubu ekle';

  @override
  String get ruleFormAddGroupExcept => 'İstisna ekle';

  @override
  String get ruleFormAddAnd => 've ayrıca';

  @override
  String get ruleFormAddValue => 'ya da başka bir değer';

  @override
  String get ruleFormField => 'Neye bakılsın';

  @override
  String get ruleFormComparison => 'Nasıl';

  @override
  String get ruleFormValue => 'Değer';

  @override
  String get ruleFormRemove => 'Kaldır';

  @override
  String get ruleFormNot => 'değil';

  @override
  String get ruleFormOr => 'ya da';

  @override
  String get ruleFormIs => 'Doğruysa';

  @override
  String get ruleFormIsNot => 'Doğru değilse';

  @override
  String get ruleFormComparisonsEquals => 'tam olarak şu';

  @override
  String get ruleFormComparisonsContains => 'şunu içeriyor';

  @override
  String get ruleFormComparisonsStartsWith => 'şununla başlıyor';

  @override
  String get ruleFormComparisonsEndsWith => 'şununla bitiyor';

  @override
  String get ruleFormComparisonsRegex => 'şu desene uyuyor';

  @override
  String get ruleFormComparisonsRegexIgnoreCase =>
      'şu desene uyuyor (büyük/küçük harf fark etmez)';

  @override
  String get ruleFormFieldsLogMessage => 'Satır';

  @override
  String get ruleFormFieldsLogProgram => 'Program';

  @override
  String get ruleFormFieldsLogHostName => 'Sunucu';

  @override
  String get ruleFormFieldsLogUnit => 'systemd birimi';

  @override
  String get ruleFormFieldsLogCommand => 'Süreç';

  @override
  String get ruleFormFieldsLogFilePath => 'Log dosyası';

  @override
  String get ruleFormFieldsLogSyslogHost => 'Satırdaki sunucu adı';

  @override
  String get ruleFormFieldsLogSource => 'journald ya da dosya';

  @override
  String get ruleFormFieldsLogPid => 'Süreç numarası';

  @override
  String get ruleFormFieldsLogSrcIp => 'adres';

  @override
  String get ruleFormFieldsLogDstIp => 'ikinci adres';

  @override
  String get ruleFormFieldsLogSrcNet => 'adres ya da /64 ağı';

  @override
  String get ruleFormFieldsLogSrcListed => 'adresin olduğu liste';

  @override
  String get ruleFormFieldsLogUser => 'kullanıcı';

  @override
  String get ruleFormFieldsLogPath => 'yol';

  @override
  String get ruleFormFieldsLogNumber => 'sayı';

  @override
  String get ruleFormFieldsImage => 'Program';

  @override
  String get ruleFormFieldsCommandLine => 'Komut satırı';

  @override
  String get ruleFormFieldsParentImage => 'Başlatan program';

  @override
  String get ruleFormFieldsUser => 'Kullanıcı';

  @override
  String get ruleFormFieldsLogonUser => 'Oturumu açan';

  @override
  String get ruleFormFieldsStartedBy => 'Kim başlattı';

  @override
  String get ruleFormFieldsCurrentDirectory => 'Dizin';

  @override
  String get ruleFormFieldsTool => 'Program türü';

  @override
  String get ruleFormFieldsRoot => 'root olarak çalışıyor';

  @override
  String get ruleFormFieldsContainer => 'Container içinde';

  @override
  String get ruleFormFieldsDeleted => 'Program dosyası silinmiş';

  @override
  String get ruleFormFieldsSocket => 'Girdi ve çıktısı bir bağlantı';

  @override
  String get ruleFormFieldsNewProgram => 'Bu kişi için yeni';

  @override
  String get ruleFormFieldsSetuid => 'setuid program';

  @override
  String get ruleFormFieldsDestination => 'Hedef';

  @override
  String get ruleFormFieldsDestinationIp => 'Adres';

  @override
  String get ruleFormFieldsDestinationPort => 'Port';

  @override
  String get ruleFormFieldsDestinationService => 'Port ve protokol';

  @override
  String get ruleFormFieldsProtocol => 'Protokol';

  @override
  String get ruleFormFieldsDestinationScope => 'Nereye';

  @override
  String get ruleFormFieldsListed => 'Bilinen kötü listede';

  @override
  String get ruleFormFieldsAllowed => 'İzin listesinde';

  @override
  String get ruleFormFieldsTargetFilename => 'Dosya';

  @override
  String get ruleFormFieldsChange => 'Ne oldu';

  @override
  String get ruleFormFieldsFileCategory => 'Dosya türü';

  @override
  String get ruleFormFieldsDetail => 'Ayrıntı';

  @override
  String get ruleFormFieldsPackage => 'Paket';

  @override
  String get ruleFormFieldsOwner => 'Sahibi';

  @override
  String get ruleFormFieldsMode => 'İzinler';

  @override
  String get ruleFormFieldsAccount => 'Hesap';

  @override
  String get ruleFormFieldsOperation => 'Ne yapıldı';

  @override
  String get ruleFormFieldsCommand => 'Komut';

  @override
  String get ruleFormFieldsRole => 'Veritabanı kullanıcısı';

  @override
  String get ruleFormFieldsClient => 'İstemci adresi';

  @override
  String get ruleFormFieldsDatabase => 'Veritabanı';

  @override
  String get ruleFormFieldsTable => 'Tablo';

  @override
  String get ruleFormFieldsObject => 'Nesne';

  @override
  String get ruleFormFieldsEngine => 'Veritabanı sistemi';

  @override
  String get ruleFormFieldsWatch => 'İzleme';

  @override
  String get ruleFormFieldsSensitive => 'Tablo izleniyor';

  @override
  String get ruleFormFieldsDecoy => 'Tuzak';

  @override
  String get ruleFormValuesTrue => 'evet';

  @override
  String get ruleFormValuesFalse => 'hayır';

  @override
  String get ruleFormValuesShell => 'kabuk (shell)';

  @override
  String get ruleFormValuesInterpreter => 'script yorumlayıcısı';

  @override
  String get ruleFormValuesDownload => 'indirme aracı';

  @override
  String get ruleFormValuesPerson => 'bir kişi';

  @override
  String get ruleFormValuesJob => 'zamanlanmış iş';

  @override
  String get ruleFormValuesPackage => 'paket yöneticisi';

  @override
  String get ruleFormValuesTcp => 'TCP';

  @override
  String get ruleFormValuesUdp => 'UDP';

  @override
  String get ruleFormValuesExternal => 'internet';

  @override
  String get ruleFormValuesInternal => 'kendi ağınız';

  @override
  String get ruleFormValuesLoopback => 'sunucunun kendisi';

  @override
  String get ruleFormValuesC2 => 'zararlı yazılım sunucusu';

  @override
  String get ruleFormValuesHijacked => 'suç ağı';

  @override
  String get ruleFormValuesTor => 'Tor';

  @override
  String get ruleFormValuesAdded => 'eklendi';

  @override
  String get ruleFormValuesModified => 'değişti';

  @override
  String get ruleFormValuesRemoved => 'silindi';

  @override
  String get ruleFormValuesKeyAdded => 'SSH anahtarı eklendi';

  @override
  String get ruleFormValuesKeyChanged => 'SSH anahtarının ayarı değişti';

  @override
  String get ruleFormValuesKeyRemoved => 'SSH anahtarı silindi';

  @override
  String get ruleFormValuesAccountShell => 'hesaba shell verildi';

  @override
  String get ruleFormValuesAccountGroup => 'hesap yetkili bir gruba girdi';

  @override
  String get ruleFormValuesSshd => 'SSH sunucusu ayarları';

  @override
  String get ruleFormValuesPam => 'oturum açma ayarları (PAM)';

  @override
  String get ruleFormValuesSudoers => 'sudo yetkileri';

  @override
  String get ruleFormValuesCron => 'zamanlanmış işler';

  @override
  String get ruleFormValuesSystemd => 'servisler';

  @override
  String get ruleFormValuesPreload => 'önceden yüklenen kütüphaneler';

  @override
  String get ruleFormValuesAuthorizedKeys => 'SSH anahtarları';

  @override
  String get ruleFormValuesSuid => 'setuid programlar';

  @override
  String get ruleFormValuesAccounts => 'hesaplar ve gruplar';

  @override
  String get ruleFormValuesProfile => 'shell başlangıç dosyaları';

  @override
  String get ruleFormValuesWatched => 'eklediğiniz dizinler';

  @override
  String get ruleFormValuesPrograms => 'kurulu programlar';

  @override
  String get ruleFormValuesWrite => 'yazdı';

  @override
  String get ruleFormValuesRead => 'okudu';

  @override
  String get ruleFormValuesSchema => 'tabloları değiştirdi';

  @override
  String get ruleFormValuesPrivilege => 'yetkileri değiştirdi';

  @override
  String get ruleFormValuesConnect => 'bağlandı';

  @override
  String get ruleFormValuesRefused => 'reddedildi';

  @override
  String get ruleFormValuesSettings => 'denetim ayarını değiştirdi';

  @override
  String get ruleFormRepeatOn => 'Yalnızca birkaç kez olursa';

  @override
  String get ruleFormRepeatAtLeast => 'En az';

  @override
  String get ruleFormRepeatTimes => 'kez, şu kadar dakika içinde:';

  @override
  String get ruleFormRepeatMinutes => 'dakika; her seferinde aynı olan:';

  @override
  String get ruleFormRepeatSameEvents => 'Aynı olayı say';

  @override
  String get ruleFormRepeatOtherEvents => 'Ondan önce gelen başka olayları say';

  @override
  String get ruleFormRepeatOtherHint => 'Önce hangi olaylar olmalı?';

  @override
  String get ruleFormRepeatNeedValue =>
      'Önce aşağıda satırdan bir değer alın, örneğin adresi. Hangi olayların birbirine ait olduğunu o söyler.';

  @override
  String get ruleFormRepeatOtherValue => 'Önceki satırlardaki aynı değer';

  @override
  String get ruleFormRepeatOtherLine =>
      'Önceki satırlardan birini yapıştırın ve içindeki değeri seçin.';

  @override
  String get ruleFormLearnOn => 'Yalnızca sunucuda yeni olan';

  @override
  String get ruleFormLearnValue => 'Yeni sayılan şey';

  @override
  String get ruleFormLearnDays => 'Önce kaç gün öğrensin';

  @override
  String get ruleFormLearnHint =>
      'openlog önce neyin normal olduğunu öğrenir ve bir şey söylemez. Sonra, daha önce görmediğini bildirir.';

  @override
  String get securityRuleFormName => 'Kuralın adı';

  @override
  String get ruleFormNamePlaceholder => 'Ne hakkında?';

  @override
  String get securityRuleFormSeverity => 'Ne kadar ciddi?';

  @override
  String get ruleFormFindingTitle => 'Bulgunun başlığı';

  @override
  String get ruleFormFindingTitleHint => 'Boşsa kuralın adı kullanılır.';

  @override
  String get ruleFormItem => 'Her biri için ayrı bulgu';

  @override
  String get ruleFormItemHint =>
      'Değeri aynı olan olaylar tek bulguda sayılır. Boşsa sunucu başına tek bulgu olur.';

  @override
  String get ruleFormRemediation => 'Ne yapılmalı';

  @override
  String get ruleFormRemediationPlaceholder => 'Mesajı gece alan kişi için.';

  @override
  String get ruleFormInsert => 'Ekle:';

  @override
  String ruleFormInsertField(String field) {
    return '$field ekle';
  }

  @override
  String get ruleFormExtractHint =>
      'Satırın değişen bir parçasını, örneğin kullanıcı adını seçin ve ona bir ad verin. Böylece başlıkta kullanılabilir.';

  @override
  String get ruleFormExtractNoLine =>
      'Bir satır eşleşince ya da \"Deneyin\" bölümüne bir satır yapıştırınca, değer alabileceğiniz satır burada görünür.';

  @override
  String get ruleFormExtractLine => 'Değer alınacak satır';

  @override
  String get ruleFormExtractOther => 'Başka satır';

  @override
  String get ruleFormExtractFound => 'Bu satırda bulunanlar:';

  @override
  String get ruleFormExtractTaken => 'Kullanılanlar:';

  @override
  String ruleFormExtractDrop(String name) {
    return '$name değerini kullanma';
  }

  @override
  String ruleFormExtractNameLabel(String text) {
    return '\"$text\" için ad';
  }

  @override
  String get ruleFormExtractNamePlaceholder => 'örneğin musteri';

  @override
  String get ruleFormExtractAdd => 'Kullan';

  @override
  String get ruleFormExtractPatterns => 'Arkadaki desenler';

  @override
  String get ruleFormMore => 'Diğer ayrıntılar';

  @override
  String get ruleFormId => 'Kimlik';

  @override
  String get ruleFormIdHint =>
      'Addan üretilir. Bulgular buna göre saklandığı için sonradan değişmez.';

  @override
  String get securityRuleFormDescription => 'Açıklama';

  @override
  String get ruleFormReferences => 'Bağlantılar, her satıra bir tane';

  @override
  String get ruleFormFalsePositives =>
      'Bilinen yanlış alarmlar, her satıra bir tane';

  @override
  String get ruleFormTags => 'Etiketler, her satıra bir tane';

  @override
  String get ruleFormTryAgain => 'Yeniden dene';

  @override
  String get ruleFormTryRunning => 'Deneniyor...';

  @override
  String get ruleFormTryPeriod => 'Şununla dene';

  @override
  String ruleFormTryFinding(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count bulgu',
    );
    return '$_temp0';
  }

  @override
  String ruleFormTryLine(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count log satırı',
    );
    return '$_temp0';
  }

  @override
  String ruleFormTryEvent(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count olay',
    );
    return '$_temp0';
  }

  @override
  String ruleFormTryFine(String findings, String lines, String period) {
    return '$period $findings açardı ($lines).';
  }

  @override
  String ruleFormTryLearning(int count, String period) {
    return '$period $count farklı değer öğrenir, hiçbir şey bildirmezdi. Sonrasında yeni bir değer böyle bir bulgu olur.';
  }

  @override
  String ruleFormTryNothing(String period) {
    return '$period hiçbir şey eşleşmedi. Bu doğru olabilir; kendi satırınızla deneyin.';
  }

  @override
  String ruleFormTryNothingRepeat(String lines, String period) {
    return '$period $lines eşleşti ama yeterince tekrarlanmadı.';
  }

  @override
  String ruleFormTryTooMany(String findings) {
    return 'Günde yaklaşık $findings açardı. Bu çok fazla; kuralı daraltın.';
  }

  @override
  String get ruleFormTryNoEvents => 'Denenecek bir şey yok.';

  @override
  String get ruleFormTryBroken => 'Henüz hazır değil. Eksikler:';

  @override
  String ruleFormTryPartial(String from, String to) {
    return 'Tek seferde okunamayacak kadar çok kayıt var. Bu sonuç yalnızca $from ile $to arası için.';
  }

  @override
  String ruleFormTryNotesLearning(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'İlk $count gün öğrenmeye ayrılır. Bu sürede kural sessizdir.',
    );
    return '$_temp0';
  }

  @override
  String ruleFormTryNotesScans(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other:
          '$count olay, openlog\'un kendi taraması yüzünden oluştuğu için sayılmadı.',
    );
    return '$_temp0';
  }

  @override
  String get ruleFormTryNotesRepeatExcept =>
      'İstisnalar, sayılan önceki olaylara uygulanmaz.';

  @override
  String get ruleFormTryNotesNoSystemLog =>
      'Hiçbir sunucu sistem logunu göndermiyor. Önce infra agent\'ta log toplamayı açın.';

  @override
  String get ruleFormTryNotesNoSensor =>
      'Bu dönemde hiçbir güvenlik sensöründen veri gelmedi.';

  @override
  String get ruleFormTryNotesNoWatch =>
      'Henüz izlenen veritabanı yok. Özel kontroller sayfasından ekleyin.';

  @override
  String ruleFormTryNotesFilesUnknown(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other:
          '$count bildirim sayılmadı, çünkü dosyaların önceki hali bilinmiyor.',
    );
    return '$_temp0';
  }

  @override
  String get ruleFormTryNotesNewProgram =>
      'Programın o kişi için yeni olup olmadığı ancak kural çalışırken belli olur, burada gösterilemez.';

  @override
  String get ruleFormTryNotesAllowedUnknown =>
      'Bağlantının izin listesinde olup olmadığı henüz bilinmiyor, burada gösterilemez.';

  @override
  String get ruleFormTryChart => 'Ne zaman bildirilirdi';

  @override
  String get ruleFormTryFindingCard => 'Bulgu';

  @override
  String get ruleFormTryMessage => 'Mesaj';

  @override
  String ruleFormTryTimes(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count kez',
    );
    return '$_temp0';
  }

  @override
  String ruleFormTryMore(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 've $count bulgu daha',
    );
    return '$_temp0';
  }

  @override
  String get ruleFormTryMatches => 'Eşleşen satırlar';

  @override
  String get ruleFormTryMissed => 'Bakılan ama eşleşmeyen satırlar';

  @override
  String ruleFormTryShowAll(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count tane daha göster',
    );
    return '$_temp0';
  }

  @override
  String get ruleFormTryShouldMatch => 'Eşleşmeli';

  @override
  String get ruleFormTryShouldNot => 'Eşleşmemeli';

  @override
  String get ruleFormTryOwn => 'Kendi satırınızla deneyin';

  @override
  String get ruleFormTryOwnHint =>
      'Logdan bir satır yapıştırın. Hiçbir yere kaydedilmez.';

  @override
  String get ruleFormTryYes => 'Bu satır eşleşiyor.';

  @override
  String ruleFormTryYesCounts(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other:
          'Bu satır sayılıyor. Öncesinde $count tane daha olursa bulguya dönüşür.',
    );
    return '$_temp0';
  }

  @override
  String get ruleFormTryNo => 'Bu satır eşleşmiyor:';

  @override
  String get ruleFormTrySamples => 'Kuralla birlikte saklananlar';

  @override
  String get ruleFormTrySamplesHint =>
      'Kuralı denetleyen örnekler: biri yanlış çıkarsa kural kaydedilmez. Siz seçmezseniz openlog yukarıdaki satırlardan iki tane alır.';

  @override
  String get ruleFormTrySampleMatch => 'eşleşmeli';

  @override
  String get ruleFormTrySampleClean => 'eşleşmemeli';

  @override
  String get ruleFormTrySampleOk => 'doğru';

  @override
  String get ruleFormTrySampleWrong => 'yanlış çıkıyor';

  @override
  String ruleFormReasonsProgram(String got, String want) {
    return '$got programından geliyor, kural ise $want programına bakıyor.';
  }

  @override
  String ruleFormReasonsProgramNone(String want) {
    return 'İçinde program adı bulunamadı; kural $want programına bakıyor.';
  }

  @override
  String get ruleFormReasonsExtract =>
      'Alınacak değerler (örneğin adres) içinde bulunamadı.';

  @override
  String ruleFormReasonsCondition(
    String comparison,
    String field,
    String values,
  ) {
    return '$field $comparison $values: burada doğru değil.';
  }

  @override
  String ruleFormReasonsExcept(String comparison, String field, String values) {
    return 'Bir istisnaya uyuyor: $field $comparison $values.';
  }

  @override
  String get ruleFormReasonsProtocol =>
      'UDP ile ilgili. Bunu istiyorsanız protokol için bir koşul ekleyin.';

  @override
  String ruleFormReasonsKnown(String got) {
    return '$got değeri zaten biliniyor.';
  }

  @override
  String get ruleFormProblemsTitle => 'Kurala bir ad';

  @override
  String get ruleFormProblemsConditions => 'En az bir koşul';

  @override
  String get ruleFormProblemsValue => 'Bir koşulun değeri';

  @override
  String get ruleFormProblemsFieldUnknown =>
      'Bir koşul, bu olaylarda olmayan bir şeye bakıyor';

  @override
  String get ruleFormProblemsNeedsText =>
      'Satırın metniyle ilgili, en az 4 harflik bir koşul. Yoksa bütün log satırlarını okumak gerekir';

  @override
  String get ruleFormProblemsPattern => 'Doğru yazılmış bir desen';

  @override
  String get ruleFormProblemsWildcard =>
      'Değerde * ve ? kullanılamaz. \"İçeriyor\", \"başlıyor\" ya da \"bitiyor\" seçin';

  @override
  String get ruleFormProblemsPlaceholderUnknown =>
      'Başlık, \"her biri için ayrı bulgu\" ya da \"yeni\" alanı satırdan alınmayan bir değer kullanıyor';

  @override
  String get ruleFormProblemsPlaceholderChanges =>
      'Başlıkta ya da \"her biri için ayrı bulgu\" alanında, her olayda değişen bir değer var';

  @override
  String get ruleFormProblemsLearnValue => 'Neyin yeni olması gerektiği';

  @override
  String get ruleFormProblemsLearnDays => '1 ile 30 gün arası öğrenme';

  @override
  String get ruleFormProblemsRepeatSame =>
      'Tekrarlanan olaylarda hangi değerin aynı olacağı';

  @override
  String get ruleFormProblemsRepeatField =>
      'Aynı değerin önceki satırlardan da alınması';

  @override
  String get ruleFormProblemsRepeatCount => '2 ile 100 arası tekrar';

  @override
  String get ruleFormProblemsRepeatWithin => 'En fazla 60 dakika';

  @override
  String get ruleFormProblemsRepeatConditions =>
      'Sayılan olaylar için daha basit koşullar';

  @override
  String get ruleFormProblemsMarkUnclear =>
      'Satırda değerin yarısı değil, tamamı seçilmeli';

  @override
  String get ruleFormProblemsMarkName =>
      'Değere başka bir ad: yalnızca harf, openlog\'un kendi kullandığı bir ad da olamaz';

  @override
  String get ruleFormProblemsMarkRange => 'Satırda seçilmiş bir değer';

  @override
  String get ruleFormProblemsMarkTwice => 'Satırdaki değerlere farklı adlar';

  @override
  String get ruleFormProblemsMarkOverlap => 'Üst üste binmeyen seçimler';

  @override
  String get ruleFormProblemsTests =>
      'Bir örnek yanlış çıkıyor; \"Kuralla birlikte saklananlar\" bölümüne bakın';

  @override
  String get ruleFormProblemsId =>
      'Küçük harf, rakam, nokta ve tireden oluşan bir kimlik';

  @override
  String get ruleFormProblemsIdReserved => 'openlog. ile başlamayan bir kimlik';

  @override
  String ruleFormProblemsYaml(String message) {
    return 'Doğru YAML: $message';
  }

  @override
  String get ruleFormProblemsTooManyValues => 'En fazla 200 değer';

  @override
  String get ruleFormYamlShow => 'Gelişmiş: YAML';

  @override
  String get ruleFormYamlHide => 'Forma dön';

  @override
  String get ruleFormYamlLabel => 'Kuralın YAML hali';

  @override
  String get ruleFormYamlHint =>
      'Sigma formatı ve openlog\'un kendi bloğu. Buradaki değişiklikler formda, formdakiler burada görünür.';

  @override
  String get ruleFormYamlComments =>
      'Kuralı burada değiştirdiğiniz sürece yorum satırları kalır. Formdaki bir değişiklik YAML\'ı yorumsuz olarak yeniden yazar.';

  @override
  String get ruleFormYamlReasonsBroken =>
      'Kuralda bir hata olduğu için form açılamıyor. Burada düzeltin.';

  @override
  String get ruleFormYamlReasonsNested =>
      'Form bu kuralı gösteremiyor: koşulların içinde koşullar var. Burada değiştirebilirsiniz, hiçbir şey kaybolmaz.';

  @override
  String get ruleFormYamlReasonsExpected =>
      'Form, beklenen kayıtları olan bir kuralı gösteremiyor. Burada değiştirebilirsiniz.';

  @override
  String get ruleFormYamlReasonsBuiltinSource =>
      'Bu kaynağı yalnızca yerleşik kurallar okuyabilir.';

  @override
  String get ruleFormYamlReasonsOther =>
      'Form bu kuraldaki her şeyi gösteremiyor. Burada değiştirebilirsiniz, hiçbir şey kaybolmaz.';

  @override
  String get ruleFormSaveCreate => 'Kuralı oluştur';

  @override
  String get ruleFormSaveUpdate => 'Kuralı kaydet';

  @override
  String get ruleFormSaveAnyway => 'Hiçbir şey eşleşmedi. Yine de kaydet';

  @override
  String get ruleFormSaveWait => 'Son değişikliğinizin denemesi bekleniyor.';

  @override
  String get ruleFormSaveNotReady => 'Eksikler tamamlanınca kaydedilebilir.';

  @override
  String get ruleFormSaveReady => 'Kaydedilebilir.';

  @override
  String get ruleFormSaveUnchanged => 'Değişiklik yok.';

  @override
  String get ruleFormLeave => 'Değişiklikleri at';

  @override
  String get securityRuleFormSaved => 'Kural kaydedildi.';

  @override
  String ruleFormDeleteQuestion(String rule) {
    return '$rule kuralı silinsin mi? Bulguları kalır.';
  }

  @override
  String get ruleFormNew => 'Yeni kural';

  @override
  String get ruleFormEdit => 'Düzenle';

  @override
  String get ruleFormDelete => 'Sil';

  @override
  String ruleFormToggle(String rule) {
    return 'Kural açık: $rule';
  }

  @override
  String get ruleFormOlder =>
      'Bu sunucu henüz formla kural yazamıyor. Sunucuyu güncelleyin ya da web konsolunu kullanın.';

  @override
  String get ruleFormLeaveQuestion => 'Kural kaydedilmedi.';

  @override
  String get ruleFormStay => 'Yazmaya devam et';
}
