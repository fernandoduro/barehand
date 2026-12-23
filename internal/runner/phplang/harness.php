<?php

namespace Barehand;

// At file level, so the user's top-level variables are real globals.
require __DIR__ . '/main.php';

main();

function main(): void
{
    $input = json_decode(stream_get_contents(STDIN), true, 512, JSON_THROW_ON_ERROR);
    $outcomes = [];
    foreach ($input['cases'] as $case) {
        $outcomes[] = runCase($case['steps'], $input['functions'], $input['signatures']);
    }
    file_put_contents(getenv('BAREHAND_OUT'), '[' . implode(',', $outcomes) . ']');
}

function runCase(array $steps, array $functions, array $signatures): string
{
    $results = [];
    $error = '';
    foreach ($steps as $step) {
        $name = array_shift($step);
        $key = strtolower(str_replace('_', '', $name));
        $function = $functions[$key] ?? $name;
        $expected = isset($signatures[$key]) ? 'expected ' . $signatures[$key] : '';
        if (!isset($functions[$key]) || !function_exists($function)) {
            $error = "no function named \"$function\"" . ($expected ? ", $expected" : '');
            break;
        }
        $reflection = new \ReflectionFunction($function);
        $mismatch = arityMismatch($reflection, count($step));
        if ($mismatch) {
            $error = "$function $mismatch" . ($expected ? "; $expected" : '');
            break;
        }
        try {
            $value = $function(...$step);
        } catch (\Throwable $e) {
            $error = $e::class . ': ' . $e->getMessage();
            break;
        }
        $void = (string) $reflection->getReturnType() === 'void';
        try {
            $results[] = json_encode($void ? [] : [$value], JSON_THROW_ON_ERROR | JSON_PRESERVE_ZERO_FRACTION);
        } catch (\JsonException $e) {
            $error = "$function returned a value that is not JSON: " . $e->getMessage();
            break;
        }
    }
    return '{"results":[' . implode(',', $results) . '],"error":' . json_encode($error, JSON_INVALID_UTF8_SUBSTITUTE) . '}';
}

function arityMismatch(\ReflectionFunction $f, int $passed): string
{
    $count = fn (int $n) => $n . ($n === 1 ? ' argument' : ' arguments');
    if ($passed < $f->getNumberOfRequiredParameters()) {
        return 'requires ' . $count($f->getNumberOfRequiredParameters()) . " but the step passes $passed";
    }
    if (!$f->isVariadic() && $passed > $f->getNumberOfParameters()) {
        return 'accepts ' . $count($f->getNumberOfParameters()) . " but the step passes $passed";
    }
    return '';
}
