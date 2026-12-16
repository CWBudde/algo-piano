(module
  (import "go" "mem" (memory 1))
  ;; axisVector stores a, b, x[6] and y[6] as consecutive four-float vectors.
  (func (export "disperse") (param $v i32) (param $samples i32)
    (local $a v128) (local $b v128) (local $z v128) (local $y v128) (local $end i32)
    (local.set $a (v128.load (local.get $v)))
    (local.set $b (v128.load offset=16 (local.get $v)))
    (local.set $z (v128.load (local.get $samples)))
    (local.set $end (i32.add (local.get $v) (i32.const 96)))
    (loop $stage
      (local.set $y (f32x4.add (f32x4.mul (local.get $b) (local.get $z)) (v128.load offset=32 (local.get $v))))
      (v128.store offset=32 (local.get $v) (f32x4.add (v128.load offset=128 (local.get $v))
        (f32x4.mul (local.get $a) (f32x4.sub (local.get $z) (local.get $y)))))
      (v128.store offset=128 (local.get $v) (f32x4.sub (local.get $z) (f32x4.mul (local.get $b) (local.get $y))))
      (local.set $z (local.get $y))
      (local.set $v (i32.add (local.get $v) (i32.const 16)))
      (br_if $stage (i32.lt_u (local.get $v) (local.get $end))))
    (v128.store (local.get $samples) (local.get $z))))
