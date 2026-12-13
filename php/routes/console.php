<?php

use App\Bench\Dataset;
use Illuminate\Support\Facades\Artisan;

Artisan::command('bench:install', function () {
    Dataset::install();
    $this->info('Schema and snapshot tables are in place.');
})->purpose('Create the benchmark schema (idempotent)');

Artisan::command('bench:seed {--force : Rebuild the snapshot even if it is complete}', function () {
    Dataset::install();
    if (Dataset::seeded() && ! $this->option('force')) {
        $this->info('Snapshot already seeded.');
    } else {
        $started = microtime(true);
        $restart = true;
        do {
            $step = Dataset::seedStep($restart);
            $restart = false;
            $this->line("  {$step['step']} (".round(microtime(true) - $started).'s)');
        } while (! $step['done']);
    }
    if (Dataset::counts()['orders'] !== Dataset::SIZES['orders']) {
        $this->info('Copying the snapshot into the live tables…');
        do {
            $step = Dataset::resetStep();
            $this->line("  {$step['step']}");
        } while (! $step['done']);
    }
    $this->info('Done.');
})->purpose('Seed the benchmark snapshot when missing and load it into the live tables');

Artisan::command('bench:reset', function () {
    $restart = true;
    do {
        $step = Dataset::resetStep($restart);
        $restart = false;
        $this->line("  {$step['step']}");
    } while (! $step['done']);
})->purpose('Copy the snapshot back into the live tables');
