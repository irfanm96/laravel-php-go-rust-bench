<?php

return [
    // Enables /bench/* (reset and info) for the load tester; empty = those routes answer 404.
    'token' => env('BENCH_TOKEN', ''),
];
