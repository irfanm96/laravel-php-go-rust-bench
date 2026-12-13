<?php

use App\Http\Controllers\BenchController;
use Illuminate\Support\Facades\Route;

Route::get('/info', [BenchController::class, 'info']);
Route::post('/seed/step', [BenchController::class, 'seedStep']);
Route::post('/reset/step', [BenchController::class, 'resetStep']);
