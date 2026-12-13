<?php

use App\Http\Controllers\ApiController;
use Illuminate\Support\Facades\Route;

Route::get('/customers/{id}', [ApiController::class, 'customer'])->whereNumber('id');
Route::post('/orders', [ApiController::class, 'storeOrder']);
