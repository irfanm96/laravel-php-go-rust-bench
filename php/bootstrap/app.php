<?php

use App\Http\Middleware\HandleInertiaRequests;
use App\Http\Middleware\RequireBenchToken;
use Illuminate\Foundation\Application;
use Illuminate\Foundation\Configuration\Exceptions;
use Illuminate\Foundation\Configuration\Middleware;
use Illuminate\Http\Request;
use Illuminate\Routing\Middleware\SubstituteBindings;
use Illuminate\Support\Facades\Route;

/*
 * No session, cookies or CSRF anywhere: the Go and Rust apps serve the same pages without them, so the comparison
 * measures the same work. Pages get Inertia only; /api and /bench are plain JSON.
 */
return Application::configure(basePath: dirname(__DIR__))
    ->withRouting(
        commands: __DIR__.'/../routes/console.php',
        using: function () {
            Route::get('/up', fn () => response('ok', 200, ['Content-Type' => 'text/plain']));
            Route::middleware([SubstituteBindings::class, HandleInertiaRequests::class])
                ->group(base_path('routes/web.php'));
            Route::prefix('api')->middleware([SubstituteBindings::class])
                ->group(base_path('routes/api.php'));
            Route::prefix('bench')->middleware([RequireBenchToken::class])
                ->group(base_path('routes/bench.php'));
        },
    )
    ->withMiddleware(function (Middleware $middleware): void {
        $middleware->trustProxies(at: '127.0.0.1');
    })
    ->withExceptions(function (Exceptions $exceptions): void {
        $exceptions->shouldRenderJsonWhen(
            fn (Request $request) => $request->is('api/*', 'bench/*') || $request->expectsJson(),
        );
    })->create();
