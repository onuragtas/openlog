--TEST--
Composer packages: sent once, without development packages, and not for short commands
--SKIPIF--
<?php require __DIR__ . '/inc/skipif.php'; if (!is_executable(dirname(PHP_BINARY) . '/php-cgi')) die('skip no php-cgi'); ?>
--FILE--
<?php
require __DIR__ . '/inc/harness.php';

function app($installed)
{
    $dir = ol_tmp('-app');
    mkdir("$dir/vendor/composer", 0777, true);
    file_put_contents("$dir/vendor/composer/ClassLoader.php", "<?php\n");
    file_put_contents("$dir/vendor/composer/installed.json", $installed);
    return $dir;
}
function code($dir)
{
    return "<?php require '$dir/vendor/composer/ClassLoader.php';";
}
function show($what, array $r)
{
    echo $what, ': ', count($r['msgs']), ' traces, ', count($r['packages']), " lists\n";
    foreach ($r['packages'] as $m) {
        echo '  ', json_encode($m['packages'], JSON_UNESCAPED_SLASHES), isset($m['packages_truncated']) ? ' truncated' : '', "\n";
    }
    foreach ($r['invalid'] as $i) {
        echo "  INVALID: $i\n";
    }
}
$package = function ($name, $version) {
    return ['name' => $name, 'version' => $version, 'version_normalized' => "$version.0", 'require' => ['php' => '^7.1', 'name' => 'x'],
        'extra' => ['nested' => [['name' => 'not/this', 'version' => '9']]], 'description' => "quotes \" and \\ and } ]"];
};
$composer2 = ['packages' => [$package('monolog/monolog', '3.5.0'), $package('phpunit/phpunit', '11.0.0'), $package('acme/own', 'dev-main')],
    'dev' => true, 'dev-package-names' => ['phpunit/phpunit']];

$dir = app(json_encode($composer2, JSON_PRETTY_PRINT));
$r = ol_run(code($dir), ['cgi' => true, 'repeat' => 5, 'ini' => ['openlog.service_name' => 'shop']]);
show('composer 2', $r);
echo '  ', $r['packages'][0]['resource']['service.name'], ' ', $r['packages'][0]['resource']['process.runtime.name'], ', trace: ', isset($r['packages'][0]['trace_id']) ? 'yes' : 'no', "\n";

show('composer 1', ol_run(code(app(json_encode([$package('a/b', 'v1.0')]))), ['cgi' => true]));
show('switched off', ol_run(code($dir), ['cgi' => true, 'ini' => ['openlog.report_packages' => '0']]));
show('not sampled', ol_run(code($dir), ['cgi' => true, 'ini' => ['openlog.sampling_ratio' => '0']]));
show('command', ol_run(code($dir)));
show('no composer', ol_run('<?php echo "";', ['cgi' => true]));
foreach (['', '{', '[]', '{"packages":[]}', 'not json', '{"packages":[{"name":"a/b","version":"1"}', "{\"packages\":[{\"name\":\"a\\u0000b\",\"version\":\"1\"}]}", str_repeat('[', 100000)] as $i => $broken) {
    $r = ol_run(code(app($broken)), ['cgi' => true]);
    if (count($r['msgs']) !== 1 || count($r['packages']) !== 0 || $r['exit'] !== 0) {
        show("broken $i", $r);
    }
}
$many = [];
for ($i = 0; $i < 4000; $i++) {
    $many[] = ['name' => "vendor/a-rather-long-package-name-$i", 'version' => '1.0.0'];
}
$r = ol_run(code(app(json_encode(['packages' => $many]))), ['cgi' => true]);
$m = $r['packages'][0];
echo 'many: ', count($m['packages']) > 1000 && count($m['packages']) < 4000 ? 'cut' : 'wrong', ', ', $m['packages_truncated'] ? 'said so' : 'silent', ', ', strlen(json_encode($m)) > 50000 ? 'full' : 'small', "\n";
--EXPECT--
composer 2: 5 traces, 1 lists
  [["monolog/monolog","3.5.0"],["acme/own","dev-main"]]
  shop php, trace: no
composer 1: 1 traces, 1 lists
  [["a/b","v1.0"]]
switched off: 1 traces, 0 lists
not sampled: 0 traces, 1 lists
  [["monolog/monolog","3.5.0"],["acme/own","dev-main"]]
command: 1 traces, 0 lists
no composer: 1 traces, 0 lists
many: cut, said so, full
