<?php

function renewals($start, $count) {
    $dates = [];
    for ($n = 1; $n <= $count; $n++) {
        $dates[] = renewal($start, $n);
    }
    return $dates;
}

function nextRenewal($start, $today) {
    [$startYear, $startMonth] = array_map('intval', explode('-', $start));
    [$year, $month] = array_map('intval', explode('-', $today));
    $n = max(($year - $startYear) * 12 + $month - $startMonth, 1);
    $next = renewal($start, $n);
    // Dates in this form sort as text.
    return $next > $today ? $next : renewal($start, $n + 1);
}

// Counts every month from the start date, so one short month never changes the later ones.
function renewal($start, $n) {
    $first = (new DateTimeImmutable(substr($start, 0, 7) . '-01'))->modify("+$n months");
    $day = min((int) substr($start, 8), (int) $first->format('t'));
    return $first->format('Y-m-') . sprintf('%02d', $day);
}
