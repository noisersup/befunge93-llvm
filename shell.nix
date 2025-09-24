{ pkgs ? import <nixpkgs> {} }:

let
  # Create a new derivation that contains a symlink to the LLVM library
  # with the name dependency expects (libLLVM-21.so instead of libLLVM.so which is provded by nixpkgs)
  llvm_with_versioned_lib = pkgs.runCommand "llvm-with-versioned-lib" {} ''
    mkdir -p $out/lib
    ln -s ${pkgs.llvm_21.lib}/lib/libLLVM.so $out/lib/libLLVM-21.so
  '';
in
pkgs.mkShell {
  buildInputs = [
    pkgs.go
    pkgs.llvm_21
    pkgs.clang_21
    llvm_with_versioned_lib
    pkgs.gdb
  ];
  shellHook = ''
    unset TEMP TMP TEMPDIR TMPDIR
    export CGO_LDFLAGS="-L${llvm_with_versioned_lib}/lib -lLLVM-21"
    export CGO_CFLAGS="-I$(llvm-config --includedir)"
    export LD_LIBRARY_PATH="${llvm_with_versioned_lib}/lib:${pkgs.llvm_21.lib}/lib:$LD_LIBRARY_PATH"
  '';
}
