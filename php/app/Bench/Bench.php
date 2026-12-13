<?php

namespace App\Bench;

/** Constants shared with the Go and Rust apps (SPEC.md). */
final class Bench
{
    /** Orders are dated before this; reports count back from it, never from NOW(). */
    public const ANCHOR = '2026-12-01 00:00:00';

    public const PER_PAGE = 25;
}
