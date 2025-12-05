const hre = require("hardhat");
const fs = require("fs");
const path = require("path");

async function main() {
    const currentTimestampInSeconds = Math.round(Date.now() / 1000);
    const unlockTime = currentTimestampInSeconds + 60;

    const Payment = await hre.ethers.getContractFactory("Payment");
    const payment = await Payment.deploy();

    await payment.waitForDeployment();

    const address = await payment.getAddress();
    console.log(`Payment contract deployed to: ${address}`);

    // Create a config file for frontend/backend to easily read
    // We'll write it to the parent directory or a shared location
    // For now, let's write to a 'config.json' in the contracts root
    const configContent = JSON.stringify({
        merchant_address: address,
        rpc_url: "http://127.0.0.1:8545",
        network: "localhost"
    }, null, 2);

    fs.writeFileSync("local_config.json", configContent);
    console.log("Configuration written to local_config.json");
}

main().catch((error) => {
    console.error(error);
    process.exitCode = 1;
});
