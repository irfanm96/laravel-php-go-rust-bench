<?php

use App\Http\Controllers\PageController;
use Illuminate\Support\Facades\Route;

Route::get('/', [PageController::class, 'dashboard']);
Route::get('/products', [PageController::class, 'products']);
Route::get('/orders/{id}', [PageController::class, 'order'])->whereNumber('id');
Route::get('/reports/sales', [PageController::class, 'sales']);
