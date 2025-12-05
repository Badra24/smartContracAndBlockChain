require("@nomicfoundation/hardhat-toolbox");

/** @type import('hardhat/config').HardhatUserConfig */
module.exports = {
    solidity: "0.8.19",
    networks: {
        hardhat: {
        },
        // sepolia: {
        //   url: "https://rpc.ankr.com/eth_sepolia",
        //   accounts: [process.env.PRIVATE_KEY]
        // }
    }
};
