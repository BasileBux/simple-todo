{
  lib,
  buildGoModule,
}:
buildGoModule {
  pname = "simple-todo";
  version = "0.1.0";

  src = lib.cleanSourceWith {
    src = ./.;
    filter = path: type: let
      base = baseNameOf (toString path);
    in
      builtins.elem base [".git" ".jj" ".direnv" "result"] == false;
  };

  vendorHash = "sha256-Gt+D69n3xUiZDkV6yClL3mJFIAELl9JWPF49JYTdLH0=";

  subPackages = ["."];

  ldflags = [
    "-s"
    "-w"
  ];

  meta = with lib; {
    description = "A tiny mobile web editor/viewer for one markdown todo file";
    homepage = "https://github.com/BasileBux/simple-todo";
    license = licenses.mit;
    mainProgram = "todo";
    platforms = platforms.linux;
  };
}
