// EIP-1193 Provider (MetaMask, Rabby, etc.)
const provider = window.ethereum;

const MERCHANT_ADDRESS = "0xYourMerchantAddressHere"; // Replace with actual address
const PAYMENT_AMOUNT_ETH = "0.01";

// DOM Elements
const connectBtn = document.getElementById('connect-btn');
const payBtn = document.getElementById('pay-btn');
const walletSection = document.getElementById('wallet-address');
const paymentSection = document.getElementById('payment-section');
const statusBox = document.getElementById('status-box');
const statusText = document.getElementById('payment-status');

let userAddress = null;

async function checkWallet() {
    if (!provider) {
        alert("Please install MetaMask or Rabby!");
        return;
    }

    const accounts = await provider.request({ method: 'eth_accounts' });
    if (accounts.length > 0) {
        handleAccountsChanged(accounts);
    }
}

function handleAccountsChanged(accounts) {
    if (accounts.length === 0) {
        console.log('Please connect to MetaMask.');
        userAddress = null;
    } else {
        userAddress = accounts[0];
        walletSection.innerText = `Connected: ${userAddress}`;
        connectBtn.style.display = 'none';
        paymentSection.style.display = 'block';
    }
}

connectBtn.addEventListener('click', async () => {
    try {
        const accounts = await provider.request({ method: 'eth_requestAccounts' });
        handleAccountsChanged(accounts);
    } catch (err) {
        console.error(err);
    }
});

payBtn.addEventListener('click', async () => {
    if (!userAddress) return;

    try {
        statusBox.style.display = 'block';
        statusText.innerText = 'Constructing Transaction...';

        // Convert ETH to Wei (Hex) - simplified. 
        // In prod, use ethers.js or BigInt for precision.
        const amountWei = "0x" + (BigInt(PAYMENT_AMOUNT_ETH * 1e18)).toString(16);

        const params = [
            {
                from: userAddress,
                to: MERCHANT_ADDRESS,
                value: amountWei,
                // gas: '0x5208', // Optional: let wallet estimate
            },
        ];

        statusText.innerText = 'Please sign in wallet...';

        const txHash = await provider.request({
            method: 'eth_sendTransaction',
            params,
        });

        statusText.innerText = `Transaction Sent! Hash: ${txHash}. Waiting for confirmation...`;

        // Start polling backend for status
        pollBackendStatus(txHash);

    } catch (err) {
        console.error(err);
        statusText.innerText = `Error: ${err.message}`;
    }
});

async function pollBackendStatus(txHash) {
    // In a real app, you would poll your Golang backend API
    // const response = await fetch(\`/api/payments/\${txHash}\`);
    console.log(`Polling status for ${txHash}...`);
}

// Initialize
checkWallet();
