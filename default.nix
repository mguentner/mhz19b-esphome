{ lib, buildGoModule }:
buildGoModule {
  pname = "mhz19b-esphome";
  version = "1.0.0";

  src = lib.cleanSource ./.;

  vendorHash = "sha256-CntiwEsbbt94++yvSQybT7Hd+cwC8pitX03zoK4IRAQ=";
  proxyVendor = true;

  meta = with lib; {
    description = "read CO2 values from a mhz19b sensor an expose using an esphome server";
    homepage = "https://github.com/mguentner/mhz19b-esphome";
    license = licenses.gpl3;
    maintainers = with maintainers; [ mguentner ];
  };
}