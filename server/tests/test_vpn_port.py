"""Checks when mykola-vpn-port moves qBittorrent to another port."""
import importlib.machinery
import importlib.util
import unittest
from pathlib import Path

SCRIPT = Path(__file__).resolve().parent.parent / "scripts" / "mykola-vpn-port"
loader = importlib.machinery.SourceFileLoader("vpn_port", str(SCRIPT))
vpn_port = importlib.util.module_from_spec(importlib.util.spec_from_loader("vpn_port", loader))
loader.exec_module(vpn_port)


class Sync(unittest.TestCase):
    def run_sync(self, listening, tcp, udp):
        moved = []
        vpn_port.sync({"tcp": tcp, "udp": udp}.get, lambda: listening, moved.append)
        return moved

    def test_same_port_leaves_qbittorrent_alone(self):
        self.assertEqual(self.run_sync(5000, 5000, 5000), [])

    def test_new_port_is_set(self):
        self.assertEqual(self.run_sync(5000, 6000, 6000), [6000])

    def test_different_tcp_and_udp_ports_are_not_set(self):
        with self.assertRaises(RuntimeError):
            self.run_sync(5000, 6000, 7000)

    def test_qbittorrent_stopped(self):
        with self.assertRaises(RuntimeError):
            self.run_sync(None, 5000, 5000)

    def test_gateway_output(self):
        self.assertEqual(vpn_port.mapped_port("Mapped public port 41472 protocol TCP to local port 39455 lifetime 60"), 41472)
        self.assertIsNone(vpn_port.mapped_port("readnatpmpresponseorretry returned -7 (FAILED)"))


if __name__ == "__main__":
    unittest.main()
