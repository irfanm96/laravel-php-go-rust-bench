<?php

namespace App\Http\Middleware;

use Closure;
use Illuminate\Http\Request;
use Symfony\Component\HttpFoundation\Response;

/** The /bench control endpoints exist only with BENCH_TOKEN set, and only for a request that sends it. */
class RequireBenchToken
{
    public function handle(Request $request, Closure $next): Response
    {
        $token = (string) config('bench.token');

        abort_if($token === '' || ! hash_equals($token, (string) $request->header('X-Bench-Token')), 404);

        return $next($request);
    }
}
